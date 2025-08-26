package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// QueryOptions представляет параметры запроса для динамического API
type QueryOptions struct {
	Filter      string `form:"$filter" example:"name eq 'John'" description:"Filter expression (e.g., name eq 'John')"`
	OrderBy     string `form:"$orderby" example:"name asc,email desc" description:"Order by expression (e.g., name asc, email desc)"`
	Top         string `form:"$top" example:"10" description:"Number of records to return"`
	Skip        string `form:"$skip" example:"0" description:"Number of records to skip"`
	Select      string `form:"$select" example:"name,email" description:"Fields to select (e.g., name,email)"`
	Search      string `form:"$search" example:"john" description:"Search term"`
	Count       string `form:"$count" example:"true" description:"Include count in response"`
	Expand      string `form:"$expand" example:"" description:"Expand related entities"`
	Format      string `form:"$format" example:"json" description:"Response format"`
	InlineCount string `form:"$inlinecount" example:"allpages" description:"Inline count option"`
}

// FilterOperator представляет операторы фильтрации
type FilterOperator string

const (
	Eq         FilterOperator = "eq"
	Ne         FilterOperator = "ne"
	Gt         FilterOperator = "gt"
	Ge         FilterOperator = "ge"
	Lt         FilterOperator = "lt"
	Le         FilterOperator = "le"
	And        FilterOperator = "and"
	Or         FilterOperator = "or"
	Not        FilterOperator = "not"
	Contains   FilterOperator = "contains"
	Startswith FilterOperator = "startswith"
	Endswith   FilterOperator = "endswith"
)

// FilterCondition представляет условие фильтрации
type FilterCondition struct {
	Field    string
	Operator FilterOperator
	Value    interface{}
	Left     *FilterCondition
	Right    *FilterCondition
}

// SortOption представляет опцию сортировки
type SortOption struct {
	Field     string
	Direction string // "asc" или "desc"
}

// PaginationOptions представляет опции пагинации
type PaginationOptions struct {
	Top  int
	Skip int
}

// QueryResult представляет результат запроса с метаданными
type QueryResult struct {
	Value      interface{} `json:"value" description:"Array of contacts matching the query"`
	Count      *int64      `json:"@odata.count,omitempty" example:"100" description:"Total count of records"`
	NextLink   string      `json:"@odata.nextLink,omitempty" example:"/contacts/query?$skip=20&$top=10" description:"Link to next page of results"`
	Context    string      `json:"@odata.context,omitempty" example:"/contacts/query" description:"OData context"`
	TotalCount *int64      `json:"@odata.totalCount,omitempty" example:"100" description:"Total count of records"`
}

// ParseQueryOptions парсит параметры запроса из URL
func ParseQueryOptions(c map[string][]string) *QueryOptions {
	options := &QueryOptions{}

	if val, ok := c["$filter"]; ok && len(val) > 0 {
		options.Filter = val[0]
	}
	if val, ok := c["$orderby"]; ok && len(val) > 0 {
		options.OrderBy = val[0]
	}
	if val, ok := c["$top"]; ok && len(val) > 0 {
		options.Top = val[0]
	}
	if val, ok := c["$skip"]; ok && len(val) > 0 {
		options.Skip = val[0]
	}
	if val, ok := c["$select"]; ok && len(val) > 0 {
		options.Select = val[0]
	}
	if val, ok := c["$search"]; ok && len(val) > 0 {
		options.Search = val[0]
	}
	if val, ok := c["$count"]; ok && len(val) > 0 {
		options.Count = val[0]
	}
	if val, ok := c["$expand"]; ok && len(val) > 0 {
		options.Expand = val[0]
	}
	if val, ok := c["$format"]; ok && len(val) > 0 {
		options.Format = val[0]
	}
	if val, ok := c["$inlinecount"]; ok && len(val) > 0 {
		options.InlineCount = val[0]
	}

	return options
}

// ParseFilter парсит строку фильтра в структуру FilterCondition
func ParseFilter(filterStr string) (*FilterCondition, error) {
	if filterStr == "" {
		return nil, nil
	}

	// Простой парсер для базовых операций
	// В реальном проекте лучше использовать полноценный парсер выражений

	// Пример: name eq 'John' and age gt 25
	parts := strings.Split(filterStr, " ")
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid filter format")
	}

	condition := &FilterCondition{
		Field:    parts[0],
		Operator: FilterOperator(parts[1]),
		Value:    parseValue(parts[2]),
	}

	return condition, nil
}

// ParseOrderBy парсит строку сортировки
func ParseOrderBy(orderByStr string) ([]SortOption, error) {
	if orderByStr == "" {
		return nil, nil
	}

	var options []SortOption
	parts := strings.Split(orderByStr, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Проверяем направление сортировки
		if strings.HasSuffix(part, " desc") {
			options = append(options, SortOption{
				Field:     strings.TrimSuffix(part, " desc"),
				Direction: "desc",
			})
		} else if strings.HasSuffix(part, " asc") {
			options = append(options, SortOption{
				Field:     strings.TrimSuffix(part, " asc"),
				Direction: "asc",
			})
		} else {
			options = append(options, SortOption{
				Field:     part,
				Direction: "asc",
			})
		}
	}

	return options, nil
}

// ParsePagination парсит параметры пагинации
func ParsePagination(top, skip string) (*PaginationOptions, error) {
	options := &PaginationOptions{}

	if top != "" {
		if val, err := strconv.Atoi(top); err == nil && val > 0 {
			options.Top = val
		}
	}

	if skip != "" {
		if val, err := strconv.Atoi(skip); err == nil && val >= 0 {
			options.Skip = val
		}
	}

	return options, nil
}

// ParseSelect парсит строку выбора полей
func ParseSelect(selectStr string) []string {
	if selectStr == "" {
		return nil
	}

	fields := strings.Split(selectStr, ",")
	var result []string

	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field != "" {
			result = append(result, field)
		}
	}

	return result
}

// parseValue парсит значение из строки
func parseValue(valueStr string) interface{} {
	// Убираем кавычки если есть
	if strings.HasPrefix(valueStr, "'") && strings.HasSuffix(valueStr, "'") {
		return strings.Trim(valueStr, "'")
	}

	// Пытаемся парсить как число
	if val, err := strconv.Atoi(valueStr); err == nil {
		return val
	}

	if val, err := strconv.ParseFloat(valueStr, 64); err == nil {
		return val
	}

	if val, err := strconv.ParseBool(valueStr); err == nil {
		return val
	}

	// Возвращаем как строку
	return valueStr
}
