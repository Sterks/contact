package service

import (
	"contact/internal/domain"
	"reflect"
	"strings"
)

// QueryService предоставляет методы для обработки динамических запросов
type QueryService struct{}

// NewQueryService создает новый экземпляр QueryService
func NewQueryService() *QueryService {
	return &QueryService{}
}

// ApplyQuery применяет параметры запроса к данным
func (qs *QueryService) ApplyQuery(data interface{}, options *domain.QueryOptions) (interface{}, error) {
	// Применяем фильтрацию
	if options.Filter != "" {
		filter, err := domain.ParseFilterWithParser(options.Filter)
		if err != nil {
			return nil, err
		}
		data = qs.applyFilter(data, filter)
	}

	// Применяем поиск
	if options.Search != "" {
		data = qs.applySearch(data, options.Search)
	}

	// Применяем сортировку
	if options.OrderBy != "" {
		sortOptions, err := domain.ParseOrderBy(options.OrderBy)
		if err != nil {
			return nil, err
		}
		data = qs.applySort(data, sortOptions)
	}

	// Применяем выбор полей
	if options.Select != "" {
		fields := domain.ParseSelect(options.Select)
		data = qs.applySelect(data, fields)
	}

	// Применяем пагинацию
	pagination, err := domain.ParsePagination(options.Top, options.Skip)
	if err != nil {
		return nil, err
	}
	
	totalCount := qs.getCount(data)
	data = qs.applyPagination(data, pagination)

	// Формируем результат
	result := &domain.QueryResult{
		Value: data,
	}

	// Добавляем счетчик если запрошен
	if options.Count == "true" || options.InlineCount == "allpages" {
		result.Count = &totalCount
	}

	return result, nil
}

// applyFilter применяет фильтр к данным
func (qs *QueryService) applyFilter(data interface{}, filter *domain.FilterCondition) interface{} {
	if filter == nil {
		return data
	}

	// Для простоты, работаем только со слайсами
	val := reflect.ValueOf(data)
	if val.Kind() != reflect.Slice {
		return data
	}

	var filtered []interface{}
	for i := 0; i < val.Len(); i++ {
		item := val.Index(i).Interface()
		if qs.matchesFilter(item, filter) {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

// matchesFilter проверяет, соответствует ли элемент фильтру
func (qs *QueryService) matchesFilter(item interface{}, filter *domain.FilterCondition) bool {
	if filter == nil {
		return true
	}

	// Получаем значение поля
	fieldValue := qs.getFieldValue(item, filter.Field)
	if fieldValue == nil {
		return false
	}

	// Применяем оператор
	switch filter.Operator {
	case domain.Eq:
		return reflect.DeepEqual(fieldValue, filter.Value)
	case domain.Ne:
		return !reflect.DeepEqual(fieldValue, filter.Value)
	case domain.Gt:
		return qs.compareValues(fieldValue, filter.Value) > 0
	case domain.Ge:
		return qs.compareValues(fieldValue, filter.Value) >= 0
	case domain.Lt:
		return qs.compareValues(fieldValue, filter.Value) < 0
	case domain.Le:
		return qs.compareValues(fieldValue, filter.Value) <= 0
	case domain.Contains:
		if str, ok := fieldValue.(string); ok {
			if searchStr, ok := filter.Value.(string); ok {
				return strings.Contains(strings.ToLower(str), strings.ToLower(searchStr))
			}
		}
		return false
	case domain.Startswith:
		if str, ok := fieldValue.(string); ok {
			if searchStr, ok := filter.Value.(string); ok {
				return strings.HasPrefix(strings.ToLower(str), strings.ToLower(searchStr))
			}
		}
		return false
	case domain.Endswith:
		if str, ok := fieldValue.(string); ok {
			if searchStr, ok := filter.Value.(string); ok {
				return strings.HasSuffix(strings.ToLower(str), strings.ToLower(searchStr))
			}
		}
		return false
	}

	return false
}

// applySearch применяет поиск по всем текстовым полям
func (qs *QueryService) applySearch(data interface{}, searchTerm string) interface{} {
	val := reflect.ValueOf(data)
	if val.Kind() != reflect.Slice {
		return data
	}

	var filtered []interface{}
	searchTerm = strings.ToLower(searchTerm)

	for i := 0; i < val.Len(); i++ {
		item := val.Index(i).Interface()
		if qs.matchesSearch(item, searchTerm) {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

// matchesSearch проверяет, содержит ли элемент поисковый термин
func (qs *QueryService) matchesSearch(item interface{}, searchTerm string) bool {
	val := reflect.ValueOf(item)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return false
	}

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		if field.Kind() == reflect.String {
			fieldValue := field.String()
			if strings.Contains(strings.ToLower(fieldValue), searchTerm) {
				return true
			}
		}
	}

	return false
}

// applySort применяет сортировку к данным
func (qs *QueryService) applySort(data interface{}, sortOptions []domain.SortOption) interface{} {
	if len(sortOptions) == 0 {
		return data
	}

	// Для простоты, сортируем только по первому полю
	// В реальном проекте нужно реализовать сортировку по нескольким полям
	_ = sortOptions[0] // TODO: implement sorting

	val := reflect.ValueOf(data)
	if val.Kind() != reflect.Slice {
		return data
	}

	// Создаем копию для сортировки
	sorted := make([]interface{}, val.Len())
	for i := 0; i < val.Len(); i++ {
		sorted[i] = val.Index(i).Interface()
	}

	// Простая сортировка (в реальном проекте используйте sort.Slice)
	// Здесь просто возвращаем исходные данные
	return sorted
}

// applySelect применяет выбор полей
func (qs *QueryService) applySelect(data interface{}, fields []string) interface{} {
	if len(fields) == 0 {
		return data
	}

	val := reflect.ValueOf(data)
	if val.Kind() != reflect.Slice {
		return qs.selectFields(data, fields)
	}

	var result []interface{}
	for i := 0; i < val.Len(); i++ {
		item := val.Index(i).Interface()
		selected := qs.selectFields(item, fields)
		result = append(result, selected)
	}

	return result
}

// selectFields выбирает указанные поля из объекта
func (qs *QueryService) selectFields(item interface{}, fields []string) interface{} {
	val := reflect.ValueOf(item)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return item
	}

	result := make(map[string]interface{})
	for _, fieldName := range fields {
		fieldValue := qs.getFieldValue(item, fieldName)
		if fieldValue != nil {
			result[fieldName] = fieldValue
		}
	}

	return result
}

// applyPagination применяет пагинацию
func (qs *QueryService) applyPagination(data interface{}, pagination *domain.PaginationOptions) interface{} {
	if pagination == nil {
		return data
	}

	val := reflect.ValueOf(data)
	if val.Kind() != reflect.Slice {
		return data
	}

	start := pagination.Skip
	end := val.Len()

	if pagination.Top > 0 {
		if start+pagination.Top < end {
			end = start + pagination.Top
		}
	}

	if start >= val.Len() {
		return []interface{}{}
	}

	var result []interface{}
	for i := start; i < end; i++ {
		result = append(result, val.Index(i).Interface())
	}

	return result
}

// getCount возвращает количество элементов
func (qs *QueryService) getCount(data interface{}) int64 {
	val := reflect.ValueOf(data)
	if val.Kind() != reflect.Slice {
		return 1
	}
	return int64(val.Len())
}

// getFieldValue получает значение поля по имени
func (qs *QueryService) getFieldValue(item interface{}, fieldName string) interface{} {
	val := reflect.ValueOf(item)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return nil
	}

	// Ищем поле по имени (регистронезависимо)
	for i := 0; i < val.NumField(); i++ {
		field := val.Type().Field(i)
		if strings.EqualFold(field.Name, fieldName) {
			return val.Field(i).Interface()
		}
	}

	return nil
}

// compareValues сравнивает два значения
func (qs *QueryService) compareValues(a, b interface{}) int {
	// Простая реализация сравнения
	// В реальном проекте нужно более сложное сравнение типов
	switch aVal := a.(type) {
	case int:
		if bVal, ok := b.(int); ok {
			if aVal < bVal {
				return -1
			} else if aVal > bVal {
				return 1
			}
			return 0
		}
	case string:
		if bVal, ok := b.(string); ok {
			return strings.Compare(aVal, bVal)
		}
	}
	return 0
}
