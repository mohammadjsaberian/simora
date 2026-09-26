package entity

type QuestionType string

const (
	QuestionSingleChoice QuestionType = "SINGLE_CHOICE"
	QuestionMultiChoice  QuestionType = "MULTI_CHOICE"
	QuestionText         QuestionType = "TEXT"
	QuestionNumber       QuestionType = "NUMBER"
	QuestionMoney        QuestionType = "MONEY"
	QuestionPercentage   QuestionType = "PERCENTAGE"
	QuestionBoolean      QuestionType = "BOOLEAN"
)

type QuestionImportance string

const (
	QuestionRequired    QuestionImportance = "REQUIRED"
	QuestionRecommended QuestionImportance = "RECOMMENDED"
	QuestionOptional    QuestionImportance = "OPTIONAL"
)

type QuestionOption struct {
	Value    string
	LabelKey string
}

type QuestionDefinition struct {
	ID               string
	Type             QuestionType
	LabelKey         string
	HintKey          string
	Section          string
	Importance       QuestionImportance
	Options          []QuestionOption
	AllowUnknown     bool
	AllowApproximate bool
	MaxSelections    int
	AllowOtherText   bool
	CapabilitiesAny  []BusinessCapability
	AnswerEquals     map[string]string
	AnsweredAll      []string
	AnsweredAny      []string
}
