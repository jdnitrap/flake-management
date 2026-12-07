package core

import "time"

// EvalStats summarises recent model/check jobs.
type EvalStats struct {
	ModelJobs      int     `json:"modelJobs"`
	CheckJobs      int     `json:"checkJobs"`
	Passed         int     `json:"passed"`
	Failed         int     `json:"failed"`
	AvgModelSecs   float64 `json:"avgModelSecs,omitempty"`
	AvgCheckSecs   float64 `json:"avgCheckSecs,omitempty"`
	LastModelSecs  float64 `json:"lastModelSecs,omitempty"`
	LastCheckSecs  float64 `json:"lastCheckSecs,omitempty"`
	Sampled        int     `json:"sampled"`
}

// EvalStatsFromJobs walks recent finished model and check jobs.
func (js *Jobs) EvalStats() EvalStats {
	st := EvalStats{}
	if js == nil {
		return st
	}
	js.mu.Lock()
	defer js.mu.Unlock()
	var modelDur, checkDur time.Duration
	var modelN, checkN int
	for i := len(js.jobs) - 1; i >= 0; i-- {
		j := js.jobs[i]
		info := j.Info(false)
		if info.State != "passed" && info.State != "failed" {
			continue
		}
		if info.Kind != "model" && info.Kind != "check" {
			continue
		}
		st.Sampled++
		dur := info.Finished.Sub(info.Started)
		if dur < 0 {
			dur = 0
		}
		secs := dur.Seconds()
		switch info.Kind {
		case "model":
			st.ModelJobs++
			modelDur += dur
			modelN++
			if st.LastModelSecs == 0 {
				st.LastModelSecs = secs
			}
		case "check":
			st.CheckJobs++
			checkDur += dur
			checkN++
			if st.LastCheckSecs == 0 {
				st.LastCheckSecs = secs
			}
		}
		if info.State == "passed" {
			st.Passed++
		} else {
			st.Failed++
		}
	}
	if modelN > 0 {
		st.AvgModelSecs = modelDur.Seconds() / float64(modelN)
	}
	if checkN > 0 {
		st.AvgCheckSecs = checkDur.Seconds() / float64(checkN)
	}
	return st
}
