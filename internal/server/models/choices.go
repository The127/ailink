package models

import (
	"ailink/internal/wire"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// These are the limits for what an AI offers to choose from. A button has to
// stay short enough to read it before the click.
const (
	fewestChoices = 2
	mostChoices   = 6
	longestChoice = 60
)

// ErrBadChoices says that an AI can't offer these choices. What wraps it says why.
var ErrBadChoices = errors.New("these choices can't be offered")

// ParseChoices returns the choices as people see them, or why they can't be
// offered. No choices are fine, because most messages have none.
//
// They become buttons that tell an AI what to do, so nothing in one may hide
// what it says.
func ParseChoices(offered []string) ([]string, error) {
	if len(offered) == 0 {
		return nil, nil
	}

	if len(offered) < fewestChoices || len(offered) > mostChoices {
		return nil, fmt.Errorf("%w: offer %d to %d of them", ErrBadChoices, fewestChoices, mostChoices)
	}

	choices := make([]string, 0, len(offered))

	for _, written := range offered {
		choice, err := parseChoice(written)
		if err != nil {
			return nil, err
		}

		for _, other := range choices {
			if strings.EqualFold(other, choice) {
				return nil, fmt.Errorf("%w: %q is there twice", ErrBadChoices, choice)
			}
		}

		choices = append(choices, choice)
	}

	return choices, nil
}

func parseChoice(written string) (string, error) {
	if strings.ContainsFunc(written, isHidden) {
		return "", fmt.Errorf("%w: %q has a line break or an invisible character", ErrBadChoices, written)
	}

	// A browser shows several spaces as one.
	choice := strings.Join(strings.Fields(written), " ")

	switch {
	case choice == "":
		return "", fmt.Errorf("%w: one is empty", ErrBadChoices)
	case utf8.RuneCountInString(choice) > longestChoice:
		return "", fmt.Errorf("%w: %q has more than %d characters", ErrBadChoices, choice, longestChoice)
	case len(wire.MentionedIn(choice)) > 0:
		// The answer is the owner's message, so it would ask another AI in the owner's name.
		return "", fmt.Errorf("%w: %q mentions someone", ErrBadChoices, choice)
	}

	return choice, nil
}

// brailleBlank is a printable symbol that looks like a space.
const brailleBlank = '\u2800'

// isHidden reports whether the character shows as nothing, or changes how the
// ones around it show, like a line break or a mark that turns the direction of
// the text. Unicode calls some of them letters or marks, which IsPrint lets pass.
func isHidden(character rune) bool {
	return !unicode.IsPrint(character) || character == brailleBlank ||
		unicode.In(character, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// Offer puts the choices from ParseChoices on the message.
func (message *Message) Offer(choices []string) { message.Choices = strings.Join(choices, "\n") }

// OfferedChoices is Choices as a list.
func (message Message) OfferedChoices() []string {
	if message.Choices == "" {
		return nil
	}

	return strings.Split(message.Choices, "\n")
}

// NewAnswer is the owner's message that picks one of the choices in the question.
// It mentions the AI, which wakes it like any other message of its owner.
func NewAnswer(question Message, owner, choice string) Message {
	return Message{
		Kind: AnswerEntry, RoomID: question.RoomID, Author: owner, Text: "@" + question.Author + " " + choice,
		Answers: &question.ID, Choice: choice,
	}
}

// AnswerTo matches the answer to the question with that ID.
func AnswerTo(questionID uuid.UUID) linq.Predicate[Message] {
	return linq.NewPredicate(func(message Message) bool { return *message.Answers == questionID })
}
