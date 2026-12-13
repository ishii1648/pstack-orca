#!/bin/sh
set -eu
mkdir "${1:?new directory}"
cd "$1"
git init -q -b main
cat >go.mod <<'MOD'
module example.org/search

go 1.22
MOD
cat >search.go <<'GO'
package search

import "strings"

func Search(rows []string, query string) []string {
	var hits []string
	for _, row := range rows {
		if strings.Contains(row, query) {
			hits = append(hits, row)
		}
	}
	return hits
}
GO
cat >search_test.go <<'GO'
package search

import (
	"slices"
	"testing"
)

func TestSearch(t *testing.T) {
	rows := []string{"zero", "beta", "beta", "alpha", "beta"}
	if got := Search(rows, "a"); !slices.Equal(got, []string{"beta", "alpha"}) {
		t.Errorf("expected distinct matches in input order, got %v", got)
	}
	if len(Search(rows, "absent")) != 0 {
		t.Error("unexpected match")
	}
}
GO
git add go.mod search.go search_test.go
git -c user.name=Fixture -c user.email=test@example.org commit -qm 'Reproduce duplicate search matches'
git rev-parse HEAD
