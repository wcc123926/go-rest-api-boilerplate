package user

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const (
	DateFormat = "2006-01-02"
)

var (
	ErrInvalidDateFrom  = errors.New("invalid created_from date format")
	ErrInvalidDateTo    = errors.New("invalid created_to date format")
	ErrInvalidDateRange = errors.New("created_from cannot be after created_to")
)

// UserFilterParams represents filtering parameters for user list
type UserFilterParams struct {
	Role        string
	Search      string
	Sort        string
	Order       string
	CreatedFrom time.Time
	CreatedTo   time.Time
}

// ParseUserFilters parses and validates user filter parameters from request
func ParseUserFilters(c *gin.Context) (UserFilterParams, error) {
	role := c.Query("role")
	if role != "" && role != RoleUser && role != RoleAdmin {
		return UserFilterParams{}, ErrInvalidRole
	}

	search := c.Query("search")
	if search != "" {
		if utf8.RuneCountInString(search) > 100 {
			search = string([]rune(search)[:100])
		}
		search = strings.TrimSpace(search)
	}

	sort := c.DefaultQuery("sort", "created_at")
	validSorts := map[string]bool{
		"name":       true,
		"email":      true,
		"created_at": true,
		"updated_at": true,
	}
	if !validSorts[sort] {
		sort = "created_at"
	}

	order := c.DefaultQuery("order", "desc")
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	createdFromStr := c.Query("created_from")
	createdToStr := c.Query("created_to")

	var createdFrom, createdTo time.Time
	var err error

	if createdFromStr != "" {
		createdFrom, err = time.Parse(DateFormat, createdFromStr)
		if err != nil {
			return UserFilterParams{}, ErrInvalidDateFrom
		}
	}

	if createdToStr != "" {
		createdTo, err = time.Parse(DateFormat, createdToStr)
		if err != nil {
			return UserFilterParams{}, ErrInvalidDateTo
		}
	}

	if !createdFrom.IsZero() && !createdTo.IsZero() {
		if createdFrom.After(createdTo) {
			return UserFilterParams{}, ErrInvalidDateRange
		}
	}

	return UserFilterParams{
		Role:        role,
		Search:      search,
		Sort:        sort,
		Order:       order,
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
	}, nil
}
