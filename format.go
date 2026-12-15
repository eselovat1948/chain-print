package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

// Status classifies a link by how close it sits to its expiry.
type Status string

const (
	// StatusValid means the link expires beyond the warning window.
	StatusValid Status = "valid"
	// StatusExpiring means the link expires inside the warning window.
	StatusExpiring Status = "expiring"
	// StatusExpired means the link is already outside its validity window.
	StatusExpired Status = "expired"
)

// Classify ranks a link against now and the warning window in days.
func Classify(link Link, now time.Time, warnDays int) Status {
	remaining := link.NotAfter.Sub(now)
	switch {
	case remaining <= 0:
		return StatusExpired
	case remaining <= time.Duration(warnDays)*24*time.Hour:
		return StatusExpiring
	default:
		return StatusValid
	}
}

// DaysLeft reports whole days until expiry, rounded toward zero.
func DaysLeft(link Link, now time.Time) int {
	return int(link.NotAfter.Sub(now).Hours() / 24)
}

// Worst folds the chain into its most urgent status.
func Worst(c Chain, now time.Time, warnDays int) Status {
	worst := StatusValid
	for _, link := range c.Links {
		switch Classify(link, now, warnDays) {
		case StatusExpired:
			return StatusExpired
		case StatusExpiring:
			worst = StatusExpiring
		}
	}
	return worst
}

// FormatChain writes an aligned table with one row per link.
func FormatChain(w io.Writer, c Chain, now time.Time, warnDays int) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "host: %s\nfetched: %s\n\n", c.Host, c.Fetched.Format(time.RFC3339))
	fmt.Fprintln(tw, "IDX\tSUBJECT\tISSUER\tEXPIRES\tDAYS\tSTATUS")
	for _, link := range c.Links {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%d\t%s\n",
			link.Index,
			clip(link.Subject, 44),
			clip(link.Issuer, 28),
			link.NotAfter.Format("2006-01-02"),
			DaysLeft(link, now),
			Classify(link, now, warnDays),
		)
	}
	return tw.Flush()
}

// clip shortens long distinguished names so the table stays readable.
func clip(s string, limit int) string {
	if len(s) <= limit || limit < 4 {
		return s
	}
	return s[:limit-3] + "..."
}

type jsonRow struct {
	Link
	DaysLeft int    `json:"days_left"`
	Status   Status `json:"status"`
}

type jsonReport struct {
	Host     string    `json:"host"`
	Fetched  time.Time `json:"fetched"`
	WarnDays int       `json:"warn_days"`
	Links    []jsonRow `json:"links"`
}

// FormatJSON writes the same information as FormatChain in JSON form.
func FormatJSON(w io.Writer, c Chain, now time.Time, warnDays int) error {
	report := jsonReport{Host: c.Host, Fetched: c.Fetched, WarnDays: warnDays}
	for _, link := range c.Links {
		report.Links = append(report.Links, jsonRow{
			Link:     link,
			DaysLeft: DaysLeft(link, now),
			Status:   Classify(link, now, warnDays),
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}
