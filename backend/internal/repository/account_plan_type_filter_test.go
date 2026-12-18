package repository

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizedAccountPlanTypeCandidates(t *testing.T) {
	tests := []struct {
		filter string
		want   []string
	}{
		{filter: "Free", want: []string{"free"}},
		{filter: "Plus", want: []string{"plus"}},
		{filter: "Pro 20x", want: []string{"pro", "chatgptpro"}},
		{filter: "Pro 5x", want: []string{"prolite"}},
		{filter: "Business Standard", want: []string{"team"}},
		{filter: "Business Premium", want: []string{"business", "selfservebusinessprolite", "selfservebusinessusagebased"}},
		{filter: "K12", want: []string{"k12", "edu", "education", "chatgptedu", "chatgpteducation", "eduplus", "edupro"}},
	}

	for _, tt := range tests {
		t.Run(tt.filter, func(t *testing.T) {
			require.Equal(t, tt.want, normalizedAccountPlanTypeCandidates(tt.filter))
		})
	}
}
