package core

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// MaintenanceWindow is one weekly window (local or named tz).
type MaintenanceWindow struct {
	Weekday   string `json:"weekday"` // monday … sunday (case-insensitive)
	StartHour int    `json:"startHour"`
	EndHour   int    `json:"endHour"` // exclusive; may be < start for overnight
	TZ        string `json:"tz,omitempty"`
}

// MaintenanceConfig is $NIXMGR_DATA/maintenance.json.
type MaintenanceConfig struct {
	Enabled bool                `json:"enabled"`
	Cron    string              `json:"cron,omitempty"` // optional note / cron expression for UI
	Windows []MaintenanceWindow `json:"windows,omitempty"`
	Note    string              `json:"note,omitempty"`
}

// MaintenanceInfo is what Info() and GET /api/maintenance expose.
type MaintenanceInfo struct {
	MaintenanceConfig
	Active      bool   `json:"active"`
	NextSummary string `json:"nextSummary,omitempty"`
}

func (s *Service) maintenancePath() string {
	return s.dataFile("maintenance.json")
}

func (s *Service) readMaintenance() (MaintenanceConfig, error) {
	p := s.maintenancePath()
	cfg := MaintenanceConfig{Windows: []MaintenanceWindow{}}
	if p == "" {
		return cfg, nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, errorf(ErrInvalid, "maintenance.json: %v", err)
	}
	if cfg.Windows == nil {
		cfg.Windows = []MaintenanceWindow{}
	}
	return cfg, nil
}

// GetMaintenance returns config plus whether a window is active now.
func (s *Service) GetMaintenance() (MaintenanceInfo, error) {
	cfg, err := s.readMaintenance()
	if err != nil {
		return MaintenanceInfo{}, err
	}
	info := MaintenanceInfo{MaintenanceConfig: cfg}
	now := time.Now()
	info.Active = cfg.Enabled && inMaintenanceWindow(cfg, now)
	info.NextSummary = maintenanceNextSummary(cfg, now)
	return info, nil
}

// SetMaintenance writes maintenance.json under DataDir.
func (s *Service) SetMaintenance(cfg MaintenanceConfig) error {
	p := s.maintenancePath()
	if p == "" {
		return errorf(ErrInvalid, "set NIXMGR_DATA to store a maintenance window")
	}
	for i, w := range cfg.Windows {
		w.Weekday = strings.ToLower(strings.TrimSpace(w.Weekday))
		if weekdayIndex(w.Weekday) < 0 {
			return errorf(ErrInvalid, "invalid weekday %q", cfg.Windows[i].Weekday)
		}
		if w.StartHour < 0 || w.StartHour > 23 || w.EndHour < 0 || w.EndHour > 23 {
			return errorf(ErrInvalid, "hours must be 0–23")
		}
		cfg.Windows[i] = w
	}
	if cfg.Windows == nil {
		cfg.Windows = []MaintenanceWindow{}
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := ensureParent(p); err != nil {
		return err
	}
	return writeAtomic(p, b)
}

// RefuseOutsideMaintenance returns ErrConflict when colmena apply is blocked.
func (s *Service) RefuseOutsideMaintenance(force bool) error {
	cfg, err := s.readMaintenance()
	if err != nil {
		return err
	}
	if !cfg.Enabled || force {
		return nil
	}
	if inMaintenanceWindow(cfg, time.Now()) {
		return nil
	}
	sum := maintenanceNextSummary(cfg, time.Now())
	if sum == "" {
		sum = "no window configured"
	}
	return errorf(ErrConflict, "maintenance is enabled and now is outside a window (%s); pass force:true to override", sum)
}

func weekdayIndex(w string) int {
	switch strings.ToLower(w) {
	case "sunday", "sun":
		return int(time.Sunday)
	case "monday", "mon":
		return int(time.Monday)
	case "tuesday", "tue", "tues":
		return int(time.Tuesday)
	case "wednesday", "wed":
		return int(time.Wednesday)
	case "thursday", "thu", "thur", "thurs":
		return int(time.Thursday)
	case "friday", "fri":
		return int(time.Friday)
	case "saturday", "sat":
		return int(time.Saturday)
	}
	return -1
}

func windowLocation(w MaintenanceWindow) *time.Location {
	if w.TZ == "" {
		return time.Local
	}
	loc, err := time.LoadLocation(w.TZ)
	if err != nil {
		return time.Local
	}
	return loc
}

func inMaintenanceWindow(cfg MaintenanceConfig, now time.Time) bool {
	if len(cfg.Windows) == 0 {
		// Enabled with no windows: treat as always closed (refuse apply).
		return false
	}
	for _, w := range cfg.Windows {
		loc := windowLocation(w)
		local := now.In(loc)
		if int(local.Weekday()) != weekdayIndex(w.Weekday) {
			continue
		}
		h := local.Hour()
		if w.StartHour == w.EndHour {
			return true // whole day
		}
		if w.StartHour < w.EndHour {
			if h >= w.StartHour && h < w.EndHour {
				return true
			}
		} else { // overnight
			if h >= w.StartHour || h < w.EndHour {
				return true
			}
		}
	}
	return false
}

func maintenanceNextSummary(cfg MaintenanceConfig, now time.Time) string {
	if !cfg.Enabled {
		return "disabled"
	}
	if len(cfg.Windows) == 0 {
		if cfg.Cron != "" {
			return "cron: " + cfg.Cron
		}
		return "enabled, no weekly windows"
	}
	if inMaintenanceWindow(cfg, now) {
		return "active now"
	}
	// Find next window within 8 days.
	best := ""
	var bestAt time.Time
	for _, w := range cfg.Windows {
		loc := windowLocation(w)
		wd := weekdayIndex(w.Weekday)
		for d := 0; d < 8; d++ {
			day := now.In(loc).AddDate(0, 0, d)
			if int(day.Weekday()) != wd {
				continue
			}
			start := time.Date(day.Year(), day.Month(), day.Day(), w.StartHour, 0, 0, 0, loc)
			if !start.After(now) && d == 0 {
				continue
			}
			if best == "" || start.Before(bestAt) {
				bestAt = start
				best = fmt.Sprintf("%s (%s %02d:00–%02d:00)", start.Format(time.RFC3339), w.Weekday, w.StartHour, w.EndHour)
			}
			break
		}
	}
	if best == "" {
		return "no upcoming window"
	}
	return "next: " + best
}
