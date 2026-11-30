package message

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/reijo1337/ToxicBot/internal/features/chathistory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// spec: GEN-034
func TestGenerator_TextReplyPrompt_ProfanitySupportsThoughtButIsOptional(t *testing.T) {
	t.Parallel()

	prompt := captureTextReplyPromptForRules(t)

	assertTextReplyPromptRule(t, prompt,
		"мат остаётся естественной речью персонажа",
		"мат — твоя обычная речь", "мат остаётся обычной речью", "мат остаётся естественной речью",
	)
	assertTextReplyPromptRule(t, prompt,
		"мат усиливает мысль, а не заменяет её",
		"мат усиливает мысль", "мат должен усиливать мысль",
	)
	assertTextReplyPromptRule(t, prompt,
		"мат не обязателен в каждой реплике",
		"мат не обязателен в каждой", "мат необязателен в каждой", "не требуй мат в каждой",
		"не обязан использовать мат в каждой",
	)
	assertTextReplyPromptRule(t, prompt,
		"точный токсичный ответ без мата разрешён",
		"ответ без мата", "без мата допустим", "без мата разрешён",
	)
	assertTextReplyPromptRule(t, prompt,
		"текстовое смягчение квоты мата явно имеет приоритет над базовым правилом",
		"приоритет над базов", "перекрывает базов", "заменяет базов",
	)
	assertTextReplyPromptRule(t, prompt,
		"приоритет действует только для обычного текстового ответа",
		"только для обычного текстового", "только в этом режиме", "только для этого режима",
	)
}

// spec: GEN-058
func TestGenerator_TextReplyPrompt_RequiresOneThoughtAboutCurrentMessage(t *testing.T) {
	t.Parallel()

	prompt := captureTextReplyPromptForRules(t)

	assertTextReplyPromptRule(t, prompt,
		"ответ строится вокруг одной конкретной мысли",
		"одну конкретную мысль", "одна конкретная мысль",
	)
	assertTextReplyPromptRule(t, prompt,
		"мысль относится к реплике с now=true",
		`now="true"`,
	)
	assertTextReplyPromptRule(t, prompt,
		"ответ не должен быть набором несвязанных оскорблений",
		"набор несвязанных оскорблений", "набором несвязанных оскорблений",
		"не набор оскорблений", "не набором оскорблений",
	)
	assertTextReplyPromptRule(t, prompt,
		"старая тема допустима только при прямой связи с текущей репликой",
		"только при прямой связи", "только если прямо связ", "лишь при прямой связи",
	)
}

// spec: GEN-059
func TestGenerator_TextReplyPrompt_DoesNotTurnQuotesOrBotClaimsIntoFacts(t *testing.T) {
	t.Parallel()

	prompt := captureTextReplyPromptForRules(t)

	assertTextReplyPromptRule(
		t,
		prompt,
		"автор, адресат, цитируемый и третьи лица различаются как отдельные роли",
		"\n- Различай автора текущей реплики, её адресата, цитируемого человека и обсуждаемых людей или третьих лиц. Не смешивай их слова, действия и личные факты.",
	)
	assertTextReplyPromptRule(
		t,
		prompt,
		"чужие слова, цитаты и упоминания не доказывают личные факты об авторе",
		"\n- Чужие слова, цитаты и упоминания не доказательство личных фактов об авторе текущей реплики.",
	)
	assertTextReplyPromptRule(
		t,
		prompt,
		"прежние утверждения и ошибки бота не доказывают личные факты",
		"\n- Прежние ответы бота или ассистента, их утверждения и ошибки не доказательство личных фактов об авторе или других участниках.",
	)
}

func captureTextReplyPromptForRules(t *testing.T) string {
	t.Helper()

	recorder := &reactionPromptRecorder{}
	g := &Generator{
		ai:           recorder,
		systemPrompt: DefaultSystemPromptBase(),
	}

	history := []chathistory.Entry{
		{
			ID:     1,
			Time:   time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC),
			Author: "@alice",
			Text:   "Максим вчера потерял ключи",
		},
		{
			ID:      2,
			Time:    time.Date(2026, 11, 30, 12, 1, 0, 0, time.UTC),
			Author:  "Игорь Б.",
			Text:    "Алиса сама во всём виновата",
			FromBot: true,
		},
		{
			ID:     3,
			Time:   time.Date(2026, 11, 30, 12, 2, 0, 0, time.UTC),
			Author: "@alice",
			Text:   "Максим сказал: «ключи потеряла я». Это его цитата, а не моё признание",
		},
	}
	res := g.GetMessageTextWithHistory(context.Background(), history, 1.0, true)

	require.Equal(t, AiGenerationStrategy, res.Strategy)
	require.NotEmpty(t, recorder.messages)
	require.Equal(t, RoleSystem, recorder.messages[0].Role)

	return recorder.messages[0].Content
}

func assertTextReplyPromptRule(
	t *testing.T,
	prompt string,
	rule string,
	alternatives ...string,
) {
	t.Helper()

	normalizedPrompt := strings.ToLower(prompt)
	for _, alternative := range alternatives {
		if strings.Contains(normalizedPrompt, strings.ToLower(alternative)) {
			return
		}
	}

	assert.Failf(
		t,
		"В системном промпте обычного текстового ответа нет требуемого правила",
		"%s; ожидался один из фрагментов: %q",
		rule,
		alternatives,
	)
}
