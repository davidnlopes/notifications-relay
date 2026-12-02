package route

import (
	"slices"

	"github.com/davidnlopes/notifications-relay/internal/event"
)

type Conditions map[string][]string

type Route struct {
	Name    string
	Sources []string
	Types   []string
	Where   Conditions
	Unless  Conditions
	Sinks   []string
}

func (r Route) Matches(e event.Event) bool {
	if len(r.Sources) > 0 && !slices.Contains(r.Sources, e.Source) {
		return false
	}
	if len(r.Types) > 0 && !slices.Contains(r.Types, e.Type) {
		return false
	}
	for attribute, values := range r.Where {
		actual, present := e.Attributes[attribute]
		if !present || !slices.Contains(values, actual) {
			return false
		}
	}
	for attribute, values := range r.Unless {
		if actual, present := e.Attributes[attribute]; present && slices.Contains(values, actual) {
			return false
		}
	}
	return true
}

func Sinks(routes []Route, e event.Event) []string {
	var sinks []string
	for _, r := range routes {
		if !r.Matches(e) {
			continue
		}
		for _, sink := range r.Sinks {
			if !slices.Contains(sinks, sink) {
				sinks = append(sinks, sink)
			}
		}
	}
	return sinks
}
