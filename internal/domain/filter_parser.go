package domain

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// FilterParser парсит OData-подобные выражения фильтрации
type FilterParser struct {
	input string
	pos   int
	tokens []Token
}

// Token представляет токен в выражении фильтра
type Token struct {
	Type    TokenType
	Value   string
	Position int
}

// TokenType представляет тип токена
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenIdentifier
	TokenString
	TokenNumber
	TokenOperator
	TokenLParen
	TokenRParen
	TokenComma
	TokenWhitespace
)

// NewFilterParser создает новый парсер фильтров
func NewFilterParser(input string) *FilterParser {
	return &FilterParser{
		input: input,
		pos:   0,
	}
}

// Parse парсит выражение фильтра
func (fp *FilterParser) Parse() (*FilterCondition, error) {
	fp.tokenize()
	
	if len(fp.tokens) == 0 {
		return nil, nil
	}
	
	return fp.parseExpression()
}

// tokenize разбивает входную строку на токены
func (fp *FilterParser) tokenize() {
	fp.tokens = []Token{}
	
	for fp.pos < len(fp.input) {
		ch := fp.input[fp.pos]
		
		switch {
		case unicode.IsSpace(rune(ch)):
			fp.skipWhitespace()
		case ch == '(':
			fp.tokens = append(fp.tokens, Token{Type: TokenLParen, Value: "(", Position: fp.pos})
			fp.pos++
		case ch == ')':
			fp.tokens = append(fp.tokens, Token{Type: TokenRParen, Value: ")", Position: fp.pos})
			fp.pos++
		case ch == ',':
			fp.tokens = append(fp.tokens, Token{Type: TokenComma, Value: ",", Position: fp.pos})
			fp.pos++
		case ch == '\'':
			fp.readString()
		case unicode.IsLetter(rune(ch)):
			fp.readIdentifier()
		case unicode.IsDigit(rune(ch)) || ch == '-':
			fp.readNumber()
		default:
			fp.readOperator()
		}
	}
	
	fp.tokens = append(fp.tokens, Token{Type: TokenEOF, Value: "", Position: fp.pos})
}

// skipWhitespace пропускает пробельные символы
func (fp *FilterParser) skipWhitespace() {
	for fp.pos < len(fp.input) && unicode.IsSpace(rune(fp.input[fp.pos])) {
		fp.pos++
	}
}

// readString читает строковый литерал
func (fp *FilterParser) readString() {
	start := fp.pos
	fp.pos++ // пропускаем открывающую кавычку
	
	for fp.pos < len(fp.input) && fp.input[fp.pos] != '\'' {
		fp.pos++
	}
	
	if fp.pos < len(fp.input) {
		fp.pos++ // пропускаем закрывающую кавычку
	}
	
	value := fp.input[start+1 : fp.pos-1] // убираем кавычки
	fp.tokens = append(fp.tokens, Token{Type: TokenString, Value: value, Position: start})
}

// readIdentifier читает идентификатор
func (fp *FilterParser) readIdentifier() {
	start := fp.pos
	
	for fp.pos < len(fp.input) && (unicode.IsLetter(rune(fp.input[fp.pos])) || unicode.IsDigit(rune(fp.input[fp.pos])) || fp.input[fp.pos] == '_') {
		fp.pos++
	}
	
	value := fp.input[start:fp.pos]
	fp.tokens = append(fp.tokens, Token{Type: TokenIdentifier, Value: value, Position: start})
}

// readNumber читает числовой литерал
func (fp *FilterParser) readNumber() {
	start := fp.pos
	
	// пропускаем знак минус
	if fp.input[fp.pos] == '-' {
		fp.pos++
	}
	
	for fp.pos < len(fp.input) && unicode.IsDigit(rune(fp.input[fp.pos])) {
		fp.pos++
	}
	
	// проверяем десятичную точку
	if fp.pos < len(fp.input) && fp.input[fp.pos] == '.' {
		fp.pos++
		for fp.pos < len(fp.input) && unicode.IsDigit(rune(fp.input[fp.pos])) {
			fp.pos++
		}
	}
	
	value := fp.input[start:fp.pos]
	fp.tokens = append(fp.tokens, Token{Type: TokenNumber, Value: value, Position: start})
}

// readOperator читает оператор
func (fp *FilterParser) readOperator() {
	start := fp.pos
	
	// Читаем операторы длиной 2 символа
	if fp.pos+1 < len(fp.input) {
		twoCharOp := fp.input[fp.pos : fp.pos+2]
		if isTwoCharOperator(twoCharOp) {
			fp.pos += 2
			fp.tokens = append(fp.tokens, Token{Type: TokenOperator, Value: twoCharOp, Position: start})
			return
		}
	}
	
	// Читаем операторы длиной 1 символ
	if fp.pos < len(fp.input) {
		oneCharOp := string(fp.input[fp.pos])
		if isOneCharOperator(oneCharOp) {
			fp.pos++
			fp.tokens = append(fp.tokens, Token{Type: TokenOperator, Value: oneCharOp, Position: start})
			return
		}
	}
	
	// Если не распознали оператор, пропускаем символ
	fp.pos++
}

// isTwoCharOperator проверяет, является ли строка двухсимвольным оператором
func isTwoCharOperator(op string) bool {
	twoCharOps := []string{"eq", "ne", "gt", "ge", "lt", "le", "and", "or"}
	for _, validOp := range twoCharOps {
		if op == validOp {
			return true
		}
	}
	return false
}

// isOneCharOperator проверяет, является ли символ однозначным оператором
func isOneCharOperator(op string) bool {
	oneCharOps := []string{"=", "!", ">", "<", "&", "|"}
	for _, validOp := range oneCharOps {
		if op == validOp {
			return true
		}
	}
	return false
}

// parseExpression парсит выражение
func (fp *FilterParser) parseExpression() (*FilterCondition, error) {
	return fp.parseOrExpression()
}

// parseOrExpression парсит OR выражение
func (fp *FilterParser) parseOrExpression() (*FilterCondition, error) {
	left, err := fp.parseAndExpression()
	if err != nil {
		return nil, err
	}
	
	for fp.currentToken().Type == TokenOperator && (fp.currentToken().Value == "or" || fp.currentToken().Value == "|") {
		_ = fp.currentToken().Value // оператор or
		fp.nextToken()
		
		right, err := fp.parseAndExpression()
		if err != nil {
			return nil, err
		}
		
		left = &FilterCondition{
			Operator: Or,
			Left:     left,
			Right:    right,
		}
	}
	
	return left, nil
}

// parseAndExpression парсит AND выражение
func (fp *FilterParser) parseAndExpression() (*FilterCondition, error) {
	left, err := fp.parseComparisonExpression()
	if err != nil {
		return nil, err
	}
	
	for fp.currentToken().Type == TokenOperator && (fp.currentToken().Value == "and" || fp.currentToken().Value == "&") {
		_ = fp.currentToken().Value // оператор and
		fp.nextToken()
		
		right, err := fp.parseComparisonExpression()
		if err != nil {
			return nil, err
		}
		
		left = &FilterCondition{
			Operator: And,
			Left:     left,
			Right:    right,
		}
	}
	
	return left, nil
}

// parseComparisonExpression парсит выражение сравнения
func (fp *FilterParser) parseComparisonExpression() (*FilterCondition, error) {
	if fp.currentToken().Type == TokenOperator && fp.currentToken().Value == "not" {
		fp.nextToken()
		
		operand, err := fp.parseComparisonExpression()
		if err != nil {
			return nil, err
		}
		
		return &FilterCondition{
			Operator: Not,
			Left:     operand,
		}, nil
	}
	
	if fp.currentToken().Type == TokenLParen {
		fp.nextToken()
		expr, err := fp.parseExpression()
		if err != nil {
			return nil, err
		}
		
		if fp.currentToken().Type != TokenRParen {
			return nil, fmt.Errorf("expected ')' at position %d", fp.currentToken().Position)
		}
		fp.nextToken()
		
		return expr, nil
	}
	
	// Парсим простое сравнение: field operator value
	if fp.currentToken().Type != TokenIdentifier {
		return nil, fmt.Errorf("expected identifier at position %d", fp.currentToken().Position)
	}
	
	field := fp.currentToken().Value
	fp.nextToken()
	
	if fp.currentToken().Type != TokenOperator {
		return nil, fmt.Errorf("expected operator at position %d", fp.currentToken().Position)
	}
	
	operator := fp.currentToken().Value
	fp.nextToken()
	
	value, err := fp.parseValue()
	if err != nil {
		return nil, err
	}
	
	return &FilterCondition{
		Field:    field,
		Operator: FilterOperator(operator),
		Value:    value,
	}, nil
}

// parseValue парсит значение
func (fp *FilterParser) parseValue() (interface{}, error) {
	switch fp.currentToken().Type {
	case TokenString:
		value := fp.currentToken().Value
		fp.nextToken()
		return value, nil
	case TokenNumber:
		value := fp.currentToken().Value
		fp.nextToken()
		return fp.parseNumber(value)
	case TokenIdentifier:
		value := fp.currentToken().Value
		fp.nextToken()
		
		// Проверяем булевые значения
		switch strings.ToLower(value) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		case "null":
			return nil, nil
		default:
			return value, nil
		}
	default:
		return nil, fmt.Errorf("unexpected token type at position %d", fp.currentToken().Position)
	}
}

// parseNumber парсит числовое значение
func (fp *FilterParser) parseNumber(value string) (interface{}, error) {
	// Пытаемся парсить как целое число
	if i, err := strconv.Atoi(value); err == nil {
		return i, nil
	}
	
	// Пытаемся парсить как число с плавающей точкой
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		return f, nil
	}
	
	return nil, fmt.Errorf("invalid number: %s", value)
}

// currentToken возвращает текущий токен
func (fp *FilterParser) currentToken() Token {
	if fp.pos >= len(fp.tokens) {
		return Token{Type: TokenEOF}
	}
	return fp.tokens[fp.pos]
}

// nextToken переходит к следующему токену
func (fp *FilterParser) nextToken() {
	fp.pos++
}

// ParseFilterWithParser использует улучшенный парсер для разбора фильтра
func ParseFilterWithParser(filterStr string) (*FilterCondition, error) {
	if filterStr == "" {
		return nil, nil
	}
	
	parser := NewFilterParser(filterStr)
	return parser.Parse()
}
