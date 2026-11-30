package config

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type values struct {
	project string
	file    map[string]string
	lookup  func(string) (string, bool)
	err     error
}

func (v *values) text(name, fallback string) string {
	sys, _ := v.lookup(name)
	for _, value := range []string{sys, v.file[name]} {
		if value := strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return fallback
}

func (v *values) path(name, fallback string) string {
	sys, _ := v.lookup(name)
	if value := strings.TrimSpace(sys); value != "" {
		return value
	}
	value := v.text(name, fallback)
	if filepath.IsAbs(value) {
		return value
	}
	return filepath.Join(v.project, value)
}

func (v *values) integer(name string, fallback, lower, upper int) int {
	value, err := strconv.Atoi(v.text(name, strconv.Itoa(fallback)))
	if err != nil || value < lower || value > upper {
		v.invalid(name, fmt.Sprintf("must be an integer between %d and %d", lower, upper))
	}
	return value
}

func (v *values) decimal(name string, fallback, lower, upper float64) float64 {
	value, err := strconv.ParseFloat(v.text(name, strconv.FormatFloat(fallback, 'g', -1, 64)), 64)
	if err != nil || math.IsNaN(value) || value < lower || value > upper {
		v.invalid(name, fmt.Sprintf("must be a finite number between %g and %g", lower, upper))
	}
	return value
}

func (v *values) duration(name string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(v.text(name, fallback.String()))
	if err != nil || value <= 0 {
		v.invalid(name, "must be a positive duration such as 5s or 3m")
	}
	return value
}

func (v *values) invalid(name, reason string) {
	if v.err == nil {
		v.err = fmt.Errorf("%s %s", name, reason)
	}
}
