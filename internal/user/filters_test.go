package user

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestParseUserFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name          string
		query         string
		expected      UserFilterParams
		expectedError error
	}{
		{
			name:  "default values",
			query: "",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid user role",
			query: "role=user",
			expected: UserFilterParams{
				Role:   "user",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid admin role",
			query: "role=admin",
			expected: UserFilterParams{
				Role:   "admin",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:          "invalid role returns error",
			query:         "role=superadmin",
			expected:      UserFilterParams{},
			expectedError: ErrInvalidRole,
		},
		{
			name:  "search parameter",
			query: "search=john",
			expected: UserFilterParams{
				Role:   "",
				Search: "john",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "search with whitespace trimmed",
			query: "search=" + url.QueryEscape("  john  "),
			expected: UserFilterParams{
				Role:   "",
				Search: "john",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "search exceeding 100 characters truncated",
			query: "search=" + strings.Repeat("a", 150),
			expected: UserFilterParams{
				Role:   "",
				Search: strings.Repeat("a", 100),
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid sort by name",
			query: "sort=name",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "name",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid sort by email",
			query: "sort=email",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "email",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid sort by created_at",
			query: "sort=created_at",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid sort by updated_at",
			query: "sort=updated_at",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "updated_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "invalid sort defaults to created_at",
			query: "sort=invalid_column",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid order asc",
			query: "order=asc",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "created_at",
				Order:  "asc",
			},
			expectedError: nil,
		},
		{
			name:  "valid order desc",
			query: "order=desc",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "invalid order defaults to desc",
			query: "order=random",
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "all valid parameters",
			query: "role=admin&search=john&sort=email&order=asc",
			expected: UserFilterParams{
				Role:   "admin",
				Search: "john",
				Sort:   "email",
				Order:  "asc",
			},
			expectedError: nil,
		},
		{
			name:  "empty search after whitespace trim",
			query: "search=" + url.QueryEscape("   "),
			expected: UserFilterParams{
				Role:   "",
				Search: "",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "unicode characters in search",
			query: "search=用户测试",
			expected: UserFilterParams{
				Role:   "",
				Search: "用户测试",
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "unicode search exceeding 100 characters",
			query: "search=" + strings.Repeat("用", 150),
			expected: UserFilterParams{
				Role:   "",
				Search: strings.Repeat("用", 100),
				Sort:   "created_at",
				Order:  "desc",
			},
			expectedError: nil,
		},
		{
			name:  "valid created_from date",
			query: "created_from=2024-01-01",
			expected: UserFilterParams{
				Role:        "",
				Search:      "",
				Sort:        "created_at",
				Order:       "desc",
				CreatedFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedError: nil,
		},
		{
			name:  "valid created_to date",
			query: "created_to=2024-12-31",
			expected: UserFilterParams{
				Role:      "",
				Search:    "",
				Sort:      "created_at",
				Order:     "desc",
				CreatedTo: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
			},
			expectedError: nil,
		},
		{
			name:  "valid date range",
			query: "created_from=2024-01-01&created_to=2024-12-31",
			expected: UserFilterParams{
				Role:        "",
				Search:      "",
				Sort:        "created_at",
				Order:       "desc",
				CreatedFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				CreatedTo:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
			},
			expectedError: nil,
		},
		{
			name:          "invalid created_from date format",
			query:         "created_from=01-01-2024",
			expected:      UserFilterParams{},
			expectedError: ErrInvalidDateFrom,
		},
		{
			name:          "invalid created_to date format",
			query:         "created_to=31-12-2024",
			expected:      UserFilterParams{},
			expectedError: ErrInvalidDateTo,
		},
		{
			name:          "created_from after created_to",
			query:         "created_from=2024-12-31&created_to=2024-01-01",
			expected:      UserFilterParams{},
			expectedError: ErrInvalidDateRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)

			result, err := ParseUserFilters(c)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.Role, result.Role)
				assert.Equal(t, tt.expected.Search, result.Search)
				assert.Equal(t, tt.expected.Sort, result.Sort)
				assert.Equal(t, tt.expected.Order, result.Order)
				if !tt.expected.CreatedFrom.IsZero() {
					assert.True(t, tt.expected.CreatedFrom.Equal(result.CreatedFrom))
				}
				if !tt.expected.CreatedTo.IsZero() {
					assert.True(t, tt.expected.CreatedTo.Equal(result.CreatedTo))
				}
			}
		})
	}
}
