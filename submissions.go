package posta

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"time"
)

// SubmissionsService reads a form's responses with their typed answers: pages
// of submissions, per-question figures, and CSV or JSON exports. Reading needs
// only the read scope; personal-data answers are exported only to keys with
// the admin scope.
type SubmissionsService struct{ c *Client }

// AnswerFilter filters submissions on the typed answer to one question. Build
// one with [AnswerEquals], [AnswerAtLeast], [AnswerAtMost], or
// [AnswerBetween]. Empty fields are not sent.
type AnswerFilter struct {
	// Equals matches the answer exactly. A multi-choice question matches when
	// the value is among the chosen options.
	Equals string
	// Gte and Lte bound a number, scale, rating, date, or time question.
	Gte string
	Lte string
}

// AnswerEquals matches answers equal to v, formatted with fmt.Sprint.
func AnswerEquals(v any) AnswerFilter { return AnswerFilter{Equals: fmt.Sprint(v)} }

// AnswerAtLeast matches answers greater than or equal to v.
func AnswerAtLeast(v any) AnswerFilter { return AnswerFilter{Gte: fmt.Sprint(v)} }

// AnswerAtMost matches answers less than or equal to v.
func AnswerAtMost(v any) AnswerFilter { return AnswerFilter{Lte: fmt.Sprint(v)} }

// AnswerBetween matches answers within [lo, hi], both bounds inclusive.
func AnswerBetween(lo, hi any) AnswerFilter {
	return AnswerFilter{Gte: fmt.Sprint(lo), Lte: fmt.Sprint(hi)}
}

// SubmissionQuery filters a form's submissions. Answers filters on typed
// answers, keyed by question key:
//
//	Answers: map[string]posta.AnswerFilter{
//		"department": posta.AnswerEquals("sales"),
//		"nps":        posta.AnswerAtLeast(9),
//	}
type SubmissionQuery struct {
	ListOptions
	// Status filters on the spam verdict. The server defaults to "received"
	// and "flagged": spam is not a response.
	Status string
	// Query is a free-text search over the submission.
	Query string
	// After and Before bound the result by submission time.
	After  *time.Time
	Before *time.Time
	// Tag keeps submissions carrying this tag.
	Tag string
	// Priority is "low", "normal", "high", or "urgent".
	Priority string
	Answers  map[string]AnswerFilter
}

// values encodes the query. Answer filters become field.<key>=<v>,
// field.<key>[gte]=<v>, and field.<key>[lte]=<v>.
func (o *SubmissionQuery) values(formID uint) url.Values {
	v := url.Values{}
	if o != nil {
		v = o.ListOptions.values()
		setStr(v, "status", o.Status)
		setStr(v, "q", o.Query)
		setTime(v, "after", o.After)
		setTime(v, "before", o.Before)
		setStr(v, "tag", o.Tag)
		setStr(v, "priority", o.Priority)
		keys := make([]string, 0, len(o.Answers))
		for k := range o.Answers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			f := o.Answers[k]
			setStr(v, "field."+k, f.Equals)
			setStr(v, "field."+k+"[gte]", f.Gte)
			setStr(v, "field."+k+"[lte]", f.Lte)
		}
	}
	v.Set("form_id", strconv.FormatUint(uint64(formID), 10))
	return v
}

// SubmissionOptionCount is one option of a choice question and how many
// responses chose it.
type SubmissionOptionCount struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
	Count int64  `json:"count"`
}

// SubmissionFieldSummary is what a form's responses say about one question:
// option counts for choice questions, Mean, Min, and Max for numeric ones, and
// recent Samples for text. SamplesHidden reports that text answers are not
// quoted because they are personal data the caller may not read in bulk.
type SubmissionFieldSummary struct {
	Key           string                  `json:"key"`
	Label         string                  `json:"label"`
	Type          string                  `json:"type"`
	PII           bool                    `json:"pii,omitempty"`
	Answered      int64                   `json:"answered"`
	Options       []SubmissionOptionCount `json:"options,omitempty"`
	Mean          *float64                `json:"mean,omitempty"`
	Min           *float64                `json:"min,omitempty"`
	Max           *float64                `json:"max,omitempty"`
	Samples       []string                `json:"samples,omitempty"`
	SamplesHidden bool                    `json:"samples_hidden,omitempty"`
}

// SubmissionSummary summarises a form's responses question by question.
// Truncated reports that it covers only the newest responses.
type SubmissionSummary struct {
	Total     int64                    `json:"total"`
	Truncated bool                     `json:"truncated,omitempty"`
	Fields    []SubmissionFieldSummary `json:"fields"`
}

// List returns a page of a form's submissions, newest first, with their
// typed Data.
func (s *SubmissionsService) List(formID uint, q *SubmissionQuery) (*PageableResponse[Message], error) {
	return callPage[Message](s.c, wsPath+"/form-submissions", q.values(formID))
}

// Summary returns per-question counts, averages, and recent text answers.
func (s *SubmissionsService) Summary(formID uint, q *SubmissionQuery) (*SubmissionSummary, error) {
	return get[SubmissionSummary](s.c, wsPath+"/form-submissions/summary", q.values(formID))
}

// Export downloads the matching submissions as a file, returning its bytes and
// Content-Type. Format is "csv" (question labels as headers) or "json"; empty
// means "csv".
func (s *SubmissionsService) Export(formID uint, format string, q *SubmissionQuery) ([]byte, string, error) {
	if format == "" {
		format = "csv"
	}
	v := q.values(formID)
	v.Set("format", format)
	return s.c.callRaw(wsPath+"/form-submissions/export", v)
}
