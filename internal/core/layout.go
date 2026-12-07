package core

import "os"

// FleetLayout chooses where the console reads and writes managed state.
type FleetLayout string

const (
	// LayoutOlympus is the upstream starter: hosts/<name>/managed.json, modules/fleet/, modules/managed.json.
	LayoutOlympus FleetLayout = "olympus"
	// LayoutDendritic is the jdnitrap contract: manager/hosts/<name>/managed.json, manager/fleet/, manager/managed.json.
	LayoutDendritic FleetLayout = "dendritic"
)

// LayoutFromEnv reads NIXMGR_LAYOUT (olympus|dendritic|auto). Empty or "auto" means detect.
func LayoutFromEnv() FleetLayout {
	switch os.Getenv("NIXMGR_LAYOUT") {
	case "olympus", "template":
		return LayoutOlympus
	case "dendritic":
		return LayoutDendritic
	default:
		return "" // auto
	}
}

// DetectLayout looks at the working copy. Dendritic wins when the manager sink or computers menu exists.
func (r *Repo) DetectLayout() FleetLayout {
	if r == nil || r.root == nil {
		return LayoutOlympus
	}
	for _, p := range []string{"modules/computers.nix", "manager/apply.nix", "manager/hosts"} {
		if _, err := r.root.Stat(p); err == nil {
			return LayoutDendritic
		}
	}
	return LayoutOlympus
}

// ResolveLayout returns an explicit env layout, else detection, else olympus.
func (s *Service) ResolveLayout() FleetLayout {
	if s == nil {
		return LayoutOlympus
	}
	if s.Layout != "" {
		return s.Layout
	}
	if env := LayoutFromEnv(); env != "" {
		return env
	}
	if s.Repo != nil {
		return s.Repo.DetectLayout()
	}
	return LayoutOlympus
}

func (l FleetLayout) hostManaged(host string) string {
	if l == LayoutDendritic {
		return "manager/hosts/" + host + "/managed.json"
	}
	return "hosts/" + host + "/managed.json"
}

func (l FleetLayout) sharedManaged() string {
	if l == LayoutDendritic {
		return "manager/managed.json"
	}
	return "modules/managed.json"
}

func (l FleetLayout) fleetDir() string {
	if l == LayoutDendritic {
		return "manager/fleet"
	}
	return "modules/fleet"
}

func (l FleetLayout) fleetManaged(name string) string {
	return l.fleetDir() + "/" + name + "/managed.json"
}
