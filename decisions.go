package psst

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
)

type Status string

const (
	Applied   Status = "applied"
	Dismissed Status = "dismissed"
)

type Decision struct {
	ID      string `json:"id"`
	Company string `json:"company"`
	Role    string `json:"role"`
	Status  Status `json:"status"`
}

// SetDecisionsPath selects app-specific local storage before Load.
func (s *Session) SetDecisionsPath(path string) { s.decisionsPath = path }

func (s *Session) History() []Decision {
	result := make([]Decision, 0, len(s.decisions))
	for _, d := range s.decisions {
		result = append(result, d)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (s *Session) Decide(id string, status Status) error {
	if !s.loaded {
		return errors.New("load opportunities before making a decision")
	}
	if status != Applied && status != Dismissed {
		return errors.New("choose applied or dismissed")
	}
	for _, o := range s.opportunities {
		if o.ID == id {
			next := make(map[string]Decision, len(s.decisions)+1)
			for k, v := range s.decisions {
				next[k] = v
			}
			next[id] = Decision{ID: id, Company: o.Company, Role: o.Role, Status: status}
			if err := writeDecisions(s.decisionsPath, next); err != nil {
				return fmt.Errorf("decision not saved: %w", err)
			}
			s.decisions = next
			return nil
		}
	}
	return fmt.Errorf("unknown opportunity %q", id)
}

func (s *Session) Undo(id string) error {
	if !s.loaded {
		return errors.New("load opportunities before undo")
	}
	if _, ok := s.decisions[id]; !ok {
		for _, opportunity := range s.opportunities {
			if opportunity.ID == id {
				return fmt.Errorf("No applied or dismissed status for %s at %s", opportunity.Role, opportunity.Company)
			}
		}
		return errors.New("no applied or dismissed status to clear")
	}
	next := make(map[string]Decision, len(s.decisions))
	for k, v := range s.decisions {
		if k != id {
			next[k] = v
		}
	}
	if err := writeDecisions(s.decisionsPath, next); err != nil {
		return fmt.Errorf("undo not saved: %w", err)
	}
	s.decisions = next
	return nil
}

func readDecisions(path string) (map[string]Decision, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]Decision{}, nil
	}
	if err != nil {
		return nil, err
	}
	var decisions map[string]Decision
	if err := json.Unmarshal(data, &decisions); err != nil {
		return nil, err
	}
	if decisions == nil {
		return nil, errors.New("invalid decisions file")
	}
	for id, d := range decisions {
		if id == "" || id != d.ID || (d.Status != Applied && d.Status != Dismissed) {
			return nil, errors.New("invalid decision entry")
		}
	}
	return decisions, nil
}

func writeDecisions(path string, decisions map[string]Decision) error {
	return writeAtomicJSON(path, ".psst-decisions-*", decisions)
}
