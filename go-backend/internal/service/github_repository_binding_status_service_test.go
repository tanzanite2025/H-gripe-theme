package service

import "testing"

func TestSplitGitHubRepositoryFullNameRejectsUnexpectedPathSegments(t *testing.T) {
	tests := []struct {
		value string
		valid bool
	}{
		{value: "owner/repository", valid: true},
		{value: "owner/repository.name", valid: true},
		{value: "owner/repository/contents", valid: false},
		{value: "owner/../repository", valid: false},
		{value: "owner;query/repository", valid: false},
	}
	for _, test := range tests {
		_, _, valid := splitGitHubRepositoryFullName(test.value)
		if valid != test.valid {
			t.Errorf("splitGitHubRepositoryFullName(%q) valid = %t, want %t", test.value, valid, test.valid)
		}
	}
}
