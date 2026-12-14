package overleash

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Iandenh/overleash/config"
	"github.com/Iandenh/overleash/internal/storage"
	"github.com/Iandenh/overleash/unleashengine"
	"github.com/charmbracelet/log"
	"github.com/launchdarkly/eventsource"
)

var forceEnable = Strategy{
	Name:        "default",
	Constraints: make([]Constraint, 0),
	Parameters:  make(map[string]any),
	Segments:    make([]int, 0),
	Variants:    make([]StrategyVariant, 0),
}

type OverleashContext struct {
	Config              *config.Config
	featureEnvironments []*FeatureEnvironment
	activeFeatureIdx    int
	overrides           map[string]*Override
	// mu protects mutable context and environment state. When both are needed,
	// acquire mu before a Streamer's mutex. Config and environment metadata are
	// immutable after construction.
	mu        sync.RWMutex
	refreshMu sync.Mutex // serializes refreshes without blocking state readers/writers
	lastSync  time.Time
	paused    bool
	ticker    ticker
	store     storage.Store
	client    client
	reload    time.Duration
	metrics   *metrics
}

type FeatureEnvironment struct {
	owner             *OverleashContext
	name              string
	environment       string
	token             string
	featureFile       FeatureFile
	remoteRevision    uint64 // zero until upstream, backup, or imported state is loaded
	cachedFeatureFile FeatureFile
	cachedJson        []byte
	etagOfCachedJson  string
	engine            unleashengine.Engine
	Streamer          *Streamer
	snapshot          atomic.Pointer[environmentSnapshot]
}

func (o *OverleashContext) ActiveFeatureEnvironment() *FeatureEnvironment {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.featureEnvironments[o.activeFeatureIdx]
}

func (o *OverleashContext) HasMultipleEnvironments() bool {
	return len(o.featureEnvironments) > 1
}

func (o *OverleashContext) FeatureEnvironments() []*FeatureEnvironment {
	return slices.Clone(o.featureEnvironments)
}

func (fe *FeatureEnvironment) EtagOfCachedJson() string {
	fe.owner.mu.RLock()
	defer fe.owner.mu.RUnlock()
	return fe.etagOfCachedJson
}

// CachedResponse returns an ETag and body from the same compiled state.
func (fe *FeatureEnvironment) CachedResponse() (string, []byte) {
	fe.owner.mu.RLock()
	defer fe.owner.mu.RUnlock()
	return fe.etagOfCachedJson, slices.Clone(fe.cachedJson)
}

func (fe *FeatureEnvironment) Engine() unleashengine.Engine {
	if fe.engine == nil {
		return nil
	}
	return lockedEngine{fe}
}

func (fe *FeatureEnvironment) Name() string {
	return fe.name
}

func (fe *FeatureEnvironment) Environment() string {
	return fe.environment
}

type OverrideConstraint struct {
	Enabled    bool       `json:"enabled"`
	Constraint Constraint `json:"constraint"`
}

type Override struct {
	FeatureFlag string               `json:"featureFlag"`
	Enabled     bool                 `json:"enabled"`
	IsGlobal    bool                 `json:"isGlobal"`
	Constraints []OverrideConstraint `json:"constraints"`
}

func NewOverleash(cfg *config.Config) *OverleashContext {
	o := &OverleashContext{
		Config:              cfg,
		featureEnvironments: makeFeatureEnvironments(cfg),
		activeFeatureIdx:    0,
		overrides:           make(map[string]*Override),
		lastSync:            time.Now(),
		paused:              false,
		store:               storage.NewStoreFromConfig(cfg),
		reload:              cfg.ParseReload(),
	}

	for _, fe := range o.featureEnvironments {
		fe.owner = o
	}
	return o
}

func makeFeatureEnvironments(cfg *config.Config) []*FeatureEnvironment {
	tokens := cfg.Tokens()
	features := make([]*FeatureEnvironment, len(tokens))

	for i, token := range tokens {
		env, err := ExtractEnvironment(token)
		if err != nil {
			env = "default"
		}

		var s *Streamer
		var e unleashengine.Engine

		if cfg.Streamer {
			s = NewStreamer()
		}

		if cfg.EnableFrontend {
			e = unleashengine.NewUnleashEngine()
		}

		parts := strings.SplitN(token, ".", 2)
		name := ""
		if len(parts) > 0 {
			name = parts[0]
		}

		features[i] = &FeatureEnvironment{
			name:        name,
			token:       token,
			engine:      e,
			Streamer:    s,
			environment: env,
		}
	}

	return features
}

func (o *OverleashContext) Start(ctx context.Context) {
	if o.client == nil {
		o.client = newClient(o.Upstream(), o.Config.ParseReload(), ctx)
	}

	if overrides, err := o.readOverrides(); err == nil {
		o.mu.Lock()
		o.overrides = overrides
		o.mu.Unlock()
	}

	if paused, err := o.readPaused(); err == nil {
		o.mu.Lock()
		o.paused = paused
		o.mu.Unlock()
	}

	if es, ok := o.store.(storage.EventStore); ok {
		o.registerEventStore(ctx, es)
	}

	if o.Config.RegisterMetrics {
		o.startMetrics(ctx)
	}

	if o.Config.Register {
		o.registerRemotes()
	}

	if o.Config.Delta {
		o.startStreamListeners(ctx)

		return
	}

	if err := o.initializeFeatureFiles(); err != nil {
		panic(err)
	}

	if o.reload == 0 {
		log.Info("Start without reloading")
		return
	}

	o.startFetcher(ctx)
}

func (o *OverleashContext) registerEventStore(ctx context.Context, store storage.EventStore) {
	log.Debug("Start with event store")

	store.Subscribe(ctx, func(key string, data []byte) {
		if key == "overrides.json" {
			o.mu.Lock()
			defer o.mu.Unlock()

			overrides := &map[string]*Override{}
			err := json.Unmarshal(data, overrides)
			if err != nil {
				log.Errorf("Error unmarshaling overrides: %v", err)
				return
			}

			o.overrides = *overrides

			log.Debug("Overrides loaded from store")
			o.compileFeatureFiles()
		} else if key == "paused.json" {
			o.mu.Lock()
			defer o.mu.Unlock()

			var paused bool
			if err := json.Unmarshal(data, &paused); err != nil {
				log.Errorf("Error unmarshaling paused: %v", err)
				return
			}

			o.paused = paused
			log.Debug("Paused loaded from store")
			o.compileFeatureFiles()
		} else if key == "webhook-received" {
			err := o.RefreshFeatureFiles()

			if err != nil {
				log.Errorf("Error reloading after webhook though store: %v", err)
				return
			}

			log.Debug("webhook-received loaded from store")
		}
	})
}

func (o *OverleashContext) startFetcher(ctx context.Context) {
	o.ticker = createTicker(o.reload)

	log.Infof("Start with reloading with %d seconds", int(o.reload.Seconds()))

	go func() {
		defer o.ticker.ticker.Stop()
		log.Info("Reloading remotes")

		for {
			select {
			case <-ctx.Done():
				return
			case <-o.ticker.ticker.C:
				o.loadRemotes()
			}
		}
	}()
}

func (o *OverleashContext) startStreamListeners(ctx context.Context) {
	o.ticker = createTicker(o.reload)

	log.Infof("Start with streaming")

	for idx, f := range o.FeatureEnvironments() {
		channel := make(chan eventsource.Event)

		o.client.streamFeatures(f.token, channel)

		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case event := <-channel:
					f.processSseEvent(event, o, idx == 0)
				}
			}
		}()
	}
}

func (o *OverleashContext) registerRemotes() {
	for _, featureEnvironment := range o.featureEnvironments {
		if token, ok := fromString(featureEnvironment.token); ok == true {
			o.client.registerClient(token)
		}
	}
}

func (o *OverleashContext) LoadFeatureFile(state FeatureFile) {
	state = cloneFeatureFile(state)
	o.mu.Lock()
	defer o.mu.Unlock()
	o.featureEnvironments[o.activeFeatureIdx].setRemoteFeatureFile(state)
	o.compileFeatureFiles()
}

// setRemoteFeatureFile takes ownership of the file; the state lock must be held.
func (fe *FeatureEnvironment) setRemoteFeatureFile(file FeatureFile) {
	fe.featureFile = file
	fe.remoteRevision++
}

func (o *OverleashContext) ProcessWebhook() error {
	err := o.RefreshFeatureFiles()

	if err != nil {
		log.Errorf("Error reloading after webhook: %v", err)
	}

	if es, ok := o.store.(storage.BroadcastStore); ok {
		_ = es.Broadcast("webhook-received", []byte(""))
	}

	return err
}

func (o *OverleashContext) RefreshFeatureFiles() error {
	err := o.loadRemotes()
	o.ticker.resetTicker()

	return err
}

func (o *OverleashContext) FeatureFileIdx() int {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.activeFeatureIdx
}

func (o *OverleashContext) SetFeatureFileIdx(idx int) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if idx < 0 || idx >= len(o.featureEnvironments) {
		return fmt.Errorf("invalid data file index: %d", idx)
	}

	o.activeFeatureIdx = idx

	o.featureEnvironments[idx].processMoveToActive(o)

	return nil
}

func (o *OverleashContext) AddOverride(featureFlag string, enabled bool) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	return o.persistOverrideLocked(featureFlag, &Override{
		FeatureFlag: featureFlag,
		Enabled:     enabled,
		IsGlobal:    true,
	})
}

func (o *OverleashContext) AddOverrideConstraint(featureFlag string, enabled bool, constraint Constraint) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	next := Override{FeatureFlag: featureFlag, Enabled: true}
	if override := o.overrides[featureFlag]; override != nil && !override.IsGlobal {
		next = *override
	}

	matches := func(existing OverrideConstraint) bool {
		return sameOverrideConstraint(existing.Constraint, constraint)
	}
	idx := slices.IndexFunc(next.Constraints, matches)
	if idx >= 0 && next.Constraints[idx].Enabled == enabled && !slices.ContainsFunc(next.Constraints[idx+1:], matches) {
		return nil
	}

	next.Constraints = slices.Clone(next.Constraints)
	if idx == -1 {
		next.Constraints = append(next.Constraints, OverrideConstraint{
			Enabled:    enabled,
			Constraint: cloneConstraint(constraint),
		})
	} else {
		next.Constraints[idx].Enabled = enabled
		// Older versions could persist multiple rules for the same constraint.
		tail := slices.DeleteFunc(next.Constraints[idx+1:], matches)
		next.Constraints = next.Constraints[:idx+1+len(tail)]
	}

	return o.persistOverrideLocked(featureFlag, &next)
}

// DeleteOverrideConstraint removes the rules for the given constraint from a
// constraint override, and the override itself once no rules remain. It reports
// whether a rule was removed.
func (o *OverleashContext) DeleteOverrideConstraint(featureFlag string, constraint Constraint) (bool, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	override := o.overrides[featureFlag]
	if override == nil || override.IsGlobal {
		return false, nil
	}

	remaining := slices.DeleteFunc(slices.Clone(override.Constraints), func(existing OverrideConstraint) bool {
		return sameOverrideConstraint(existing.Constraint, constraint)
	})

	if len(remaining) == len(override.Constraints) {
		return false, nil
	}

	var next *Override
	if len(remaining) > 0 {
		updated := *override
		updated.Constraints = remaining
		next = &updated
	}

	if err := o.persistOverrideLocked(featureFlag, next); err != nil {
		return false, err
	}
	return true, nil
}

// sameOverrideConstraint reports whether two constraints describe the same
// override rule. Every operator that uses Values treats them as a set, so
// their order and repeats do not matter.
func sameOverrideConstraint(a, b Constraint) bool {
	a.Values = sortedUniqueValues(a.Values)
	b.Values = sortedUniqueValues(b.Values)
	return a.Equal(b)
}

func sortedUniqueValues(values []string) []string {
	values = slices.Clone(values)
	slices.Sort(values)
	return slices.Compact(values)
}

// persistOverrideLocked saves the proposed change to one flag's override. A
// nil override removes the flag's entry. The caller must hold o.mu.
func (o *OverleashContext) persistOverrideLocked(featureFlag string, override *Override) error {
	next := maps.Clone(o.overrides)
	if override == nil {
		delete(next, featureFlag)
	} else {
		next[featureFlag] = override
	}
	return o.persistOverridesLocked(next)
}

// persistOverridesLocked saves the proposed overrides before publishing them
// locally, so a failed write leaves the current overrides in place for retry.
// The caller must hold o.mu.
func (o *OverleashContext) persistOverridesLocked(next map[string]*Override) error {
	if err := o.writeOverrides(next); err != nil {
		return err
	}
	o.overrides = next
	o.compileFeatureFiles()
	o.processOverleashStreaming()
	return nil
}

func (o *OverleashContext) DeleteOverride(featureFlag string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	return o.persistOverrideLocked(featureFlag, nil)
}

func (o *OverleashContext) DeleteAllOverride() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	return o.persistOverridesLocked(make(map[string]*Override))
}

func (o *OverleashContext) SetPaused(paused bool) {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.paused = paused

	o.compileFeatureFiles()
	o.writePaused(paused)
	o.processOverleashStreaming()
}

func (o *OverleashContext) IsPaused() bool {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.paused
}
func (fe *FeatureEnvironment) FeatureFile() FeatureFile {
	fe.owner.mu.RLock()
	defer fe.owner.mu.RUnlock()
	return cloneFeatureFile(fe.cachedFeatureFile)
}

func (fe *FeatureEnvironment) RemoteFeatureFile() FeatureFile {
	fe.owner.mu.RLock()
	defer fe.owner.mu.RUnlock()
	return cloneFeatureFile(fe.featureFile)
}

func (fe *FeatureEnvironment) Token() string {
	return fe.token
}

func (o *OverleashContext) GetRemotes() []string {
	remotes := make([]string, len(o.featureEnvironments))

	for idx, featureEnvironment := range o.featureEnvironments {
		remotes[idx] = featureEnvironment.environment
	}

	return remotes
}

func (o *OverleashContext) Upstream() string {
	if o.Config.Upstream == "" {
		return o.Config.URL
	}

	return o.Config.Upstream
}

func (fe *FeatureEnvironment) CachedJson() []byte {
	_, data := fe.CachedResponse()
	return data
}

func (o *OverleashContext) Overrides() map[string]*Override {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return cloneOverrides(o.overrides)
}

func (o *OverleashContext) LastSync() time.Time {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.lastSync
}

// compileFeatureFiles requires mu to be held exclusively after startup.
func (o *OverleashContext) compileFeatureFiles() {
	log.Debug("Compiling feature files")

	for _, featureEnvironment := range o.featureEnvironments {
		featureEnvironment.compile(o)
	}
}

func (fe *FeatureEnvironment) compile(o *OverleashContext) {
	df := fe.featureFileWithOverwrites(o)

	if fe.Streamer != nil {
		fe.Streamer.processFeature(fe.cachedFeatureFile, df, fe.featureFile)
	}

	fe.cachedFeatureFile = df

	buf := new(bytes.Buffer)
	writer := json.NewEncoder(buf)

	err := writer.Encode(df)

	if err != nil {
		log.Error(err)
		panic(err)
	}

	fe.cachedJson = buf.Bytes()

	fe.etagOfCachedJson = calculateETag(fe.cachedJson)

	if fe.engine != nil {
		// A rejected update leaves the engine on its previous state, so this
		// must not pass silently: the flags served would no longer match the
		// compiled feature file.
		if err := fe.engine.TakeState(string(fe.cachedJson)); err != nil {
			log.Errorf("Failed to update engine state for %s: %v", fe.name, err)
		}
	}
	// Overrides do not change feature names. Reuse the immutable lookup index
	// until the upstream feature slice is replaced, rather than rebuilding it for
	// every toggle or pause operation.
	var index *featureIndex
	if previous := fe.snapshot.Load(); previous != nil {
		oldFeatures := previous.remote.file.Features
		if len(oldFeatures) == len(fe.featureFile.Features) && (len(oldFeatures) == 0 || &oldFeatures[0] == &fe.featureFile.Features[0]) {
			index = previous.remote.index
		}
	}
	if index == nil {
		index = newFeatureIndex(df.Features)
	}
	fe.snapshot.Store(&environmentSnapshot{
		cached: FeatureSnapshot{file: df, index: index, json: fe.cachedJson, etag: fe.etagOfCachedJson, httpETag: `W/"` + fe.etagOfCachedJson + `"`},
		remote: FeatureSnapshot{file: fe.featureFile, index: index},
	})
}

func (fe *FeatureEnvironment) featureFileWithOverwrites(o *OverleashContext) FeatureFile {
	// Input files are owned by Overleash and never mutated in place. Overrides
	// replace feature values; unchanged nested data can be shared across versions.
	featureFile := fe.featureFile

	if o.paused || len(o.overrides) == 0 {
		return featureFile
	}
	featureFile.Features = slices.Clone(featureFile.Features)

	for _, override := range o.overrides {
		for idx, flag := range featureFile.Features {
			if flag.Name == override.FeatureFlag {
				if override.Enabled {
					strategies := mapOverrideToStrategies(override, featureFile.Features[idx])
					featureFile.Features[idx].Strategies = strategies
					// An enabled flag without strategies is on for everyone, so
					// a constraint override that leaves none must disable it.
					featureFile.Features[idx].Enabled = len(strategies) > 0
				} else {
					featureFile.Features[idx].Enabled = false
				}

				break
			}
		}
	}

	return featureFile
}

func mapOverrideToStrategies(override *Override, feature Feature) []Strategy {
	if override.IsGlobal {
		return []Strategy{forceEnable}
	}

	var strategies []Strategy

	if feature.Enabled && len(feature.Strategies) == 0 {
		// Upstream serves this flag to everyone; spell that out as a strategy
		// so disabled rules have something to constrain.
		strategies = []Strategy{forceEnable}
	} else if feature.Enabled {
		strategies = make([]Strategy, len(feature.Strategies))
		copy(strategies, feature.Strategies)
	} else {
		strategies = []Strategy{}
	}

	var enabledConstraints []Constraint
	var disabledConstraints []Constraint

	for _, constraint := range override.Constraints {
		if constraint.Enabled {
			enabledConstraints = append(enabledConstraints, constraint.Constraint)
		} else {
			constraint.Constraint.Inverted = !constraint.Constraint.Inverted

			disabledConstraints = append(disabledConstraints, constraint.Constraint)
		}
	}

	if len(disabledConstraints) > 0 {
		for idx, strategy := range strategies {
			strategies[idx].Constraints = append(slices.Clone(strategy.Constraints), disabledConstraints...)
		}
	}

	if len(enabledConstraints) > 0 {
		for _, constraint := range enabledConstraints {
			strategies = append(strategies, Strategy{
				Name: "flexibleRollout",
				Parameters: map[string]any{
					"groupId":    override.FeatureFlag,
					"rollout":    "100",
					"stickiness": "default",
				},
				Constraints: []Constraint{constraint},
				Segments:    nil,
				Variants:    make([]StrategyVariant, 0),
			})
		}
	}

	return strategies
}

func (o *OverleashContext) AddMetric(data *MetricsData) {
	if o.metrics == nil {
		return
	}

	o.metrics.metricChannel <- data
}

func (o *OverleashContext) AddRegistration(data *ClientData) {
	if o.metrics == nil {
		return
	}

	o.metrics.clientDataChannel <- data
}

func (o *OverleashContext) HasOverride(key string) (bool, bool) {
	o.mu.RLock()
	defer o.mu.RUnlock()
	override, ok := o.overrides[key]

	if !ok {
		return false, false
	}

	return true, override.Enabled
}

func (o *OverleashContext) GetOverride(key string) *Override {
	o.mu.RLock()
	defer o.mu.RUnlock()
	override, ok := o.overrides[key]

	if !ok {
		return nil
	}

	return cloneOverride(override)
}

func (o *OverleashContext) writeOverrides(overrides map[string]*Override) error {
	data, err := json.Marshal(overrides)

	if err != nil {
		return err
	}

	err = o.store.Write("overrides.json", data)

	var publishErr *storage.PublishError
	if errors.As(err, &publishErr) {
		// The overrides are stored, so apply them here as well. Other
		// instances keep their current overrides until they next load them.
		log.Warn(err.Error())
		return nil
	}

	if err != nil {
		log.Debug(err.Error())
	}

	return err
}

func (o *OverleashContext) readOverrides() (map[string]*Override, error) {
	overrides := &map[string]*Override{}

	data, err := o.store.Read("overrides.json")

	if err != nil {
		return *overrides, err
	}

	err = json.Unmarshal(data, overrides)

	if err != nil {
		return *overrides, err
	}

	return *overrides, nil
}

func (o *OverleashContext) writePaused(paused bool) error {
	data, err := json.Marshal(paused)

	if err != nil {
		return err
	}

	err = o.store.Write("paused.json", data)

	if err != nil {
		log.Debug(err.Error())
	}

	return err
}

func (o *OverleashContext) readPaused() (bool, error) {
	data, err := o.store.Read("paused.json")

	if err != nil {
		return false, err
	}

	var paused bool
	if err := json.Unmarshal(data, &paused); err != nil {
		return false, err
	}

	return paused, nil
}

func calculateETag(bytes []byte) string {
	hasher := sha256.New()
	hasher.Write(bytes)
	return hex.EncodeToString(hasher.Sum(nil))
}
