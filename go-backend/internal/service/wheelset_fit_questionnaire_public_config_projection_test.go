package service

import (
	"testing"

	wheelsetfit "commerce-platform/internal/domain/wheelsetfit"

	"github.com/stretchr/testify/require"
)

func TestWheelsetFitQuestionnairePublicConfigProjectsHelpAndUnknownAnswers(t *testing.T) {
	questionnaire := &wheelsetfit.Questionnaire{
		ProductCategorySlug: "wheelset",
		SourceLocale:        "zh_cn",
	}
	version := &wheelsetfit.Version{
		Questions: []wheelsetfit.Question{
			{
				QuestionKey: "primary_riding_use",
				AnswerKey:   "preferred_use",
				IsEnabled:   true,
				Translations: []wheelsetfit.QuestionTranslation{
					{Locale: "zh_cn", Prompt: "主要骑行用途", HelpBody: "说明用途只作为排序偏好。"},
					{Locale: "en", Prompt: "Main riding use", HelpBody: "Use is only a ranking preference."},
				},
				Options: []wheelsetfit.Option{
					{
						OptionKey:   "gravel",
						AnswerValue: "gravel",
						IsEnabled:   true,
						Translations: []wheelsetfit.OptionTranslation{
							{Locale: "zh_cn", Label: "Gravel", Description: "铺装与碎石路混合骑行。"},
							{Locale: "en", Label: "Gravel", Description: "A mix of paved roads and gravel."},
						},
					},
					{
						OptionKey:   "unknown",
						AnswerValue: "unknown",
						IsUnknown:   true,
						IsEnabled:   true,
						Translations: []wheelsetfit.OptionTranslation{
							{Locale: "zh_cn", Label: "不确定"},
							{Locale: "en", Label: "Not sure"},
						},
					},
				},
			},
			{
				QuestionKey: "wheel_size",
				AnswerKey:   "wheel_size",
				IsEnabled:   true,
				Options: []wheelsetfit.Option{
					{
						OptionKey:   "unknown",
						AnswerValue: "unknown",
						IsUnknown:   true,
						IsEnabled:   true,
					},
				},
			},
		},
	}

	config, err := buildWheelsetFitQuestionnaireConfig(questionnaire, version)
	require.NoError(t, err)
	require.Len(t, config.Nodes, 3)

	useQuestion := config.Nodes[0]
	require.Equal(t, "primary_riding_use", useQuestion.Key)
	require.Equal(t, "说明用途只作为排序偏好。", useQuestion.Helper["zh_cn"])
	require.Equal(t, useQuestion.Helper, useQuestion.HelpBody)
	require.Len(t, useQuestion.Options, 2)
	require.Equal(t, "铺装与碎石路混合骑行。", useQuestion.Options[0].Description["zh_cn"])
	require.Equal(t, map[string]string{"preferred_use": "gravel"}, useQuestion.Options[0].AnswerEffects)
	require.True(t, useQuestion.Options[1].IsUnknown)
	require.Equal(t, "preferred_use", useQuestion.Options[1].UnknownAnswerKey)
	require.Empty(t, useQuestion.Options[1].AnswerEffects)

	wheelSizeUnknownOption := config.Nodes[1].Options[0]
	require.True(t, wheelSizeUnknownOption.IsUnknown)
	require.Equal(t, "wheel_size", wheelSizeUnknownOption.UnknownAnswerKey)
	require.Equal(t, map[string]string{"wheel_size": "unknown"}, wheelSizeUnknownOption.AnswerEffects)
}
