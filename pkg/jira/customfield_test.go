package jira

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstructCustomFields(t *testing.T) {
	// Two fields share the display name "Story Points"; only the first may be set.
	configured := []IssueTypeField{
		{Name: "Story Points", Key: "customfield_10024", Schema: struct {
			DataType string `json:"type"`
			Items    string `json:"items,omitempty"`
		}{DataType: "number"}},
		{Name: "QA Tester", Key: "customfield_10065", Schema: struct {
			DataType string `json:"type"`
			Items    string `json:"items,omitempty"`
		}{DataType: "user"}},
		{Name: "Boards", Key: "customfield_10088", Schema: struct {
			DataType string `json:"type"`
			Items    string `json:"items,omitempty"`
		}{DataType: "array", Items: "option"}},
		{Name: "Story Points", Key: "customfield_10405", Schema: struct {
			DataType string `json:"type"`
			Items    string `json:"items,omitempty"`
		}{DataType: "number"}},
	}

	cases := []struct {
		name     string
		fields   map[string]string
		install  string
		expected customField
	}{
		{
			name:     "duplicate display name resolves to the first configured field",
			fields:   map[string]string{"story-points": "3"},
			expected: customField{"customfield_10024": customFieldTypeNumber(3)},
		},
		{
			name:     "raw customfield id disambiguates",
			fields:   map[string]string{"customfield_10405": "5"},
			expected: customField{"customfield_10405": customFieldTypeNumber(5)},
		},
		{
			name:     "user field on cloud uses account id",
			fields:   map[string]string{"qa-tester": "5b10a2844c20165700ede21g"},
			expected: customField{"customfield_10065": customFieldTypeUser{AccountID: "5b10a2844c20165700ede21g"}},
		},
		{
			name:     "user field on local install uses name",
			fields:   map[string]string{"qa-tester": "jdoe"},
			install:  InstallationTypeLocal,
			expected: customField{"customfield_10065": customFieldTypeUser{Name: "jdoe"}},
		},
		{
			name:   "array of options",
			fields: map[string]string{"boards": "HS Platform and Security"},
			expected: customField{
				"customfield_10088": []customFieldTypeOption{{Value: "HS Platform and Security"}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := createRequest{}
			constructCustomFields(tc.fields, configured, tc.install, &data)
			assert.Equal(t, tc.expected, data.Fields.M.customFields)
		})
	}
}
