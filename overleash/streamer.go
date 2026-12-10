package overleash

import (
	"encoding/json"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/log"
	"github.com/google/go-cmp/cmp"
)

type StreamSubscriber interface {
	// Notify must not block or call back into Overleash state methods.
	Notify(e SseEvent)
	UseActiveEnvironment() bool
	IsOverleashClient() bool
}

type SseEvent struct {
	Id             string `json:"id"`
	Event          string `json:"event"`
	Data           string `json:"data"`
	OverleashEvent bool
}

type Streamer struct {
	subscribers []StreamSubscriber
	mutex       sync.RWMutex
	i           atomic.Int64
}

func (s *Streamer) NotifyWithNewUpdateDelta(id int, events []Event, overleashEvent bool) {
	j, _ := json.Marshal(Events{events})

	for _, subscriber := range s.subscriberSnapshot() {
		subscriber.Notify(SseEvent{
			Id:             strconv.Itoa(id),
			Event:          "unleash-updated",
			Data:           string(j),
			OverleashEvent: overleashEvent,
		})
	}
}

func (s *Streamer) createNewConnectDelta(id int, events []Event) SseEvent {
	j, _ := json.Marshal(Events{events})

	return SseEvent{
		Id:             strconv.Itoa(id),
		Event:          "unleash-connected",
		Data:           string(j),
		OverleashEvent: false,
	}
}

func NewStreamer() *Streamer {
	return &Streamer{
		subscribers: make([]StreamSubscriber, 0),
		mutex:       sync.RWMutex{},
		i:           atomic.Int64{},
	}
}

func (s *Streamer) subscriberSnapshot() []StreamSubscriber {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return slices.Clone(s.subscribers)
}

func (fe *FeatureEnvironment) AddStreamerSubscriber(client StreamSubscriber) {
	o := fe.owner
	o.mu.Lock()
	defer o.mu.Unlock()
	if client.UseActiveEnvironment() {
		fe = o.featureEnvironments[o.activeFeatureIdx]
	}
	fe.addStreamerSubscriberLocked(client, o)
}

// The context state lock must be held before accessing hydration state.
func (fe *FeatureEnvironment) addStreamerSubscriberLocked(client StreamSubscriber, o *OverleashContext) {
	fe.Streamer.mutex.Lock()
	defer fe.Streamer.mutex.Unlock()

	fe.Streamer.subscribers = append(fe.Streamer.subscribers, client)

	events := []Event{
		&HydrationEvent{
			Type:             "hydration",
			EventId:          1,
			Features:         fe.cachedFeatureFile.Features,
			Segments:         fe.cachedFeatureFile.Segments,
			OriginalFeatures: fe.featureFile.Features,
		},
	}

	if client.IsOverleashClient() {
		events = append(events,
			&HydrationOverleashEvent{
				Type:      "hydration-overleash",
				EventId:   1,
				Overrides: o.overrides,
				Paused:    o.paused,
			},
		)
	}

	client.Notify(fe.Streamer.createNewConnectDelta(1, events))
}

func (fe *FeatureEnvironment) RemoveStreamerSubscriber(client StreamSubscriber) {
	fe.owner.mu.Lock()
	defer fe.owner.mu.Unlock()
	// A dashboard-driven subscriber may have moved to another environment.
	for _, environment := range fe.owner.featureEnvironments {
		if environment.Streamer != nil {
			environment.removeStreamerSubscriberLocked(client)
		}
	}
}

func (fe *FeatureEnvironment) removeStreamerSubscriberLocked(client StreamSubscriber) {
	fe.Streamer.mutex.Lock()
	defer fe.Streamer.mutex.Unlock()

	newSubs := make([]StreamSubscriber, 0, len(fe.Streamer.subscribers))
	for _, sub := range fe.Streamer.subscribers {
		if sub != client {
			newSubs = append(newSubs, sub)
		}
	}
	fe.Streamer.subscribers = newSubs
}

// processOverleashStreaming runs under the state lock so the event's overrides
// cannot change during encoding or overtake an earlier state update.
func (o *OverleashContext) processOverleashStreaming() {
	for _, e := range o.featureEnvironments {
		if e.Streamer != nil {
			if len(e.Streamer.subscriberSnapshot()) == 0 {
				continue
			}

			id := int(e.Streamer.i.Add(1))
			events := []Event{
				&HydrationOverleashEvent{
					Type:      "hydration-overleash",
					EventId:   int(e.Streamer.i.Add(1)),
					Overrides: o.overrides,
					Paused:    o.paused,
				},
			}

			if len(events) == 0 {
				return
			}

			e.Streamer.NotifyWithNewUpdateDelta(id, events, true)
		}
	}
}

// processMoveToActive requires the context state lock. Serializing switches here
// avoids taking two streamer locks in opposite order during concurrent switches.
func (fe *FeatureEnvironment) processMoveToActive(o *OverleashContext) {
	if fe.Streamer == nil {
		return
	}

	for _, fe2 := range o.featureEnvironments {
		if fe == fe2 {
			continue
		}

		if fe2.Streamer == nil {
			continue
		}

		fe.moveUsingActiveFrom(fe2, o)
	}
}

func (fe *FeatureEnvironment) moveUsingActiveFrom(f2 *FeatureEnvironment, o *OverleashContext) {
	for _, sub := range f2.Streamer.subscriberSnapshot() {
		if sub.UseActiveEnvironment() == false {
			continue
		}

		f2.removeStreamerSubscriberLocked(sub)
		fe.addStreamerSubscriberLocked(sub, o)
	}
}

func (s *Streamer) processFeature(old, new, remote FeatureFile) {
	if len(s.subscriberSnapshot()) == 0 {
		log.Debug("No subscribers, skipping processing")
		return
	}

	log.Debug("processing feature file")

	oldFlagsMap := keyFeatureFlags(old)
	newFlagsMap := keyFeatureFlags(new)
	originalFlag := keyFeatureFlags(remote)

	events := make([]Event, 0)

	id := int(s.i.Add(1))
	for flagName, feature := range newFlagsMap {
		oldFeature, ok := oldFlagsMap[flagName]

		if !ok || !cmp.Equal(oldFeature, feature) {
			originalFeature, _ := originalFlag[flagName]

			events = append(events, &FeatureUpdatedEvent{
				Type:            "feature-updated",
				EventId:         int(s.i.Add(1)),
				Feature:         feature,
				OriginalFeature: &originalFeature,
			})

			continue
		}
	}

	for _, m := range missingFeatures(oldFlagsMap, newFlagsMap) {
		events = append(events, &FeatureRemovedEvent{
			Type:        "feature-removed",
			EventId:     int(s.i.Add(1)),
			FeatureName: m.Name,
			Project:     m.Project,
		})
	}

	oldSegments := keySegments(old)
	newSegments := keySegments(new)

	for id, segment := range newSegments {
		oldSegment, ok := oldSegments[id]

		if !ok || !cmp.Equal(oldSegment, segment) {
			events = append(events, &SegmentUpdatedEvent{
				Type:    "segment-updated",
				EventId: int(s.i.Add(1)),
				Segment: segment,
			})

			continue
		}
	}

	for _, m := range missingSegments(oldSegments, newSegments) {
		events = append(events, &SegmentRemovedEvent{
			Type:      "segment-removed",
			EventId:   int(s.i.Add(1)),
			SegmentId: m.Id,
		})
	}

	if len(events) == 0 {
		return
	}

	s.NotifyWithNewUpdateDelta(id, events, false)
}

func keyFeatureFlags(file FeatureFile) map[string]Feature {
	m := make(map[string]Feature, len(file.Features))

	for _, f := range file.Features {
		m[f.Name] = f
	}

	return m
}
func keySegments(file FeatureFile) map[int]Segment {
	m := make(map[int]Segment, len(file.Segments))

	for _, s := range file.Segments {
		m[s.Id] = s
	}

	return m
}

func missingFeatures(oldMap, newMap map[string]Feature) []Feature {
	var missing []Feature
	for k, f := range oldMap {
		if _, ok := newMap[k]; !ok {
			missing = append(missing, f)
		}
	}
	return missing
}

func missingSegments(oldMap, newMap map[int]Segment) []Segment {
	var missing []Segment
	for k, f := range oldMap {
		if _, ok := newMap[k]; !ok {
			missing = append(missing, f)
		}
	}
	return missing
}

func (f Feature) Equal(other Feature) bool {
	// Compare primitive fields directly
	if f.Name != other.Name ||
		f.Type != other.Type ||
		f.Enabled != other.Enabled ||
		f.Project != other.Project ||
		f.Strategy != other.Strategy ||
		f.Description != other.Description ||
		f.ImpressionData != other.ImpressionData {
		return false
	}

	// Compare optional bool
	if (f.Stale == nil) != (other.Stale == nil) || (f.Stale != nil && *f.Stale != *other.Stale) {
		return false
	}

	// Compare time pointers
	if !timePtrEqual(f.CreatedAt, other.CreatedAt) {
		return false
	}
	if !timePtrEqual(f.LastSeenAt, other.LastSeenAt) {
		return false
	}

	// Compare slices with cmp (safe if Strategy, Variant, Dependency don't recurse back into Feature)
	opts := []cmp.Option{
		cmp.Comparer(func(t1, t2 time.Time) bool { return t1.Equal(t2) }),
		cmp.Comparer(func(t1, t2 *time.Time) bool {
			if t1 == nil && t2 == nil {
				return true
			}
			if t1 == nil || t2 == nil {
				return false
			}
			return t1.Equal(*t2)
		}),
	}

	if !cmp.Equal(f.Strategies, other.Strategies, opts...) {
		return false
	}
	if !cmp.Equal(f.Variants, other.Variants, opts...) {
		return false
	}
	if !cmp.Equal(f.Dependencies, other.Dependencies, opts...) {
		return false
	}

	// SearchTerm is ignored intentionally
	return true
}

func stringPtrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func timePtrEqual(a, b *time.Time) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Equal(*b)
}

func (s Segment) Equal(other Segment) bool {
	if s.Id != other.Id || s.Name != other.Name {
		return false
	}

	// Compare Constraints slice
	if len(s.Constraints) != len(other.Constraints) {
		return false
	}
	for i := range s.Constraints {
		if !s.Constraints[i].Equal(other.Constraints[i]) {
			return false
		}
	}

	return true
}

func (c Constraint) Equal(other Constraint) bool {
	if c.ContextName != other.ContextName ||
		c.Operator != other.Operator ||
		!stringPtrEqual(c.Value, other.Value) ||
		c.CaseInsensitive != other.CaseInsensitive ||
		c.Inverted != other.Inverted {
		return false
	}

	// Compare Values slice
	if len(c.Values) != len(other.Values) {
		return false
	}
	for i := range c.Values {
		if c.Values[i] != other.Values[i] {
			return false
		}
	}

	return true
}
