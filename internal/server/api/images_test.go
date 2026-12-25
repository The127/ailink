package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnImageHasTheTypeThatTheServerFoundOutAndNobodyKeepsIt(t *testing.T) {
	t.Parallel()

	image := models.Image{ContentType: "image/png", Content: []byte("<script>")}

	for _, test := range []struct {
		path, token string
		mediator    mediatr.Mediator
	}{
		{imagePath, userToken, mediatorAnswering[queries.ReadImage](queries.ReadImageResult{Image: image}, nil)},
		{ownImagePath, userToken, mediatorAnswering[queries.ReadOwnImage](queries.ReadOwnImageResult{Image: image}, nil)},
		{agentImagePath, agentToken, mediatorAnswering[queries.ReadImageAsAgent](queries.ReadImageAsAgentResult{Image: image}, nil)},
	} {
		// act
		response := send(test.mediator, "GET "+test.path, test.token, ``)

		// assert
		assert.Equal(t, http.StatusOK, response.Code, test.path)
		assert.Equal(t, "<script>", response.Body.String(), test.path)
		assert.Equal(t, []string{"image/png"}, response.Header().Values("Content-Type"), test.path)
		assert.Equal(t, "nosniff", response.Header().Get("X-Content-Type-Options"), test.path)
		assert.Equal(t, "no-store", response.Header().Get("Cache-Control"), test.path)
		assert.Contains(t, response.Header().Get("Content-Security-Policy"), "default-src 'self'", test.path)
	}
}

func TestAnImageThatIsNotThereIsNotFound(t *testing.T) {
	t.Parallel()

	// act
	forPerson := send(mediatorAnswering[queries.ReadImage](queries.ReadImageResult{}, models.ErrNoImage), "GET "+imagePath, userToken, ``)
	forAI := send(mediatorAnswering[queries.ReadImageAsAgent](queries.ReadImageAsAgentResult{}, models.ErrNoImage), "GET "+agentImagePath, agentToken, ``)

	// assert
	assert.Equal(t, http.StatusNotFound, forPerson.Code)
	assert.Equal(t, http.StatusNotFound, forAI.Code)
}

func TestOwnImagesAreThoseOfWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	// arrange
	var (
		listed  queries.ListOwnImages
		read    queries.ReadOwnImage
		deleted commands.DeleteOwnImage
	)

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.ListOwnImages) (queries.ListOwnImagesResult, error) {
		listed = query
		return queries.ListOwnImagesResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.ReadOwnImage) (queries.ReadOwnImageResult, error) {
		read = query
		return queries.ReadOwnImageResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.DeleteOwnImage) (commands.DeleteOwnImageResult, error) {
		deleted = command
		return commands.DeleteOwnImageResult{}, nil
	})

	imageID := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000004"))

	// act
	send(mediator, "GET /api/images?person=sam", userToken, ``)
	send(mediator, "GET "+ownImagePath+"?person=sam", userToken, ``)
	response := send(mediator, "DELETE "+ownImagePath+"?person=sam", userToken, ``)

	// assert
	assert.Equal(t, http.StatusNoContent, response.Code)
	assert.Equal(t, queries.ListOwnImages{Person: "karo"}, listed)
	assert.Equal(t, queries.ReadOwnImage{ImageID: imageID, Person: "karo"}, read)
	assert.Equal(t, commands.DeleteOwnImage{ImageID: imageID, Person: "karo"}, deleted)
}

// bodyWith is the JSON of a message with images of this size, together.
func bodyWith(t *testing.T, count, bytes int) string {
	t.Helper()

	image := map[string]string{"content": base64.StdEncoding.EncodeToString(make([]byte, bytes)), "description": "the dialog"}
	images := slices.Repeat([]map[string]string{image}, count)

	body, err := json.Marshal(map[string]any{"text": "look", "images": images})
	require.NoError(t, err)

	return string(body)
}

func TestAMessageHasRoomForItsImagesAndOtherRequestsDoNot(t *testing.T) {
	t.Parallel()

	// arrange
	var (
		posted     commands.PostMessage
		postedByAI commands.PostAsAgent
	)

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.PostMessage) (commands.PostMessageResult, error) {
		posted = command
		return commands.PostMessageResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.PostAsAgent) (commands.PostAsAgentResult, error) {
		postedByAI = command

		return commands.PostAsAgentResult{Images: map[uuid.UUID][]models.ImageInfo{{}: {{Description: "the dialog"}}}}, nil
	})
	mediatr.RegisterHandler(mediator, func(context.Context, queries.FindAgent) (queries.FindAgentResult, error) {
		return queries.FindAgentResult{}, nil
	})

	// act
	largest := send(mediator, "POST "+roomPath+"/messages", userToken, bodyWith(t, models.MostImages, models.MostImageBytes))
	tooLarge := send(mediator, "POST "+roomPath+"/messages", userToken, bodyWith(t, models.MostImages+1, models.MostImageBytes))
	longText := send(mediator, "POST "+roomPath+"/messages", userToken, `{"text":"`+strings.Repeat("x", 65537)+`"}`)
	byAI := send(mediator, "POST /api/agent/messages", agentToken, bodyWith(t, models.MostImages, models.MostImageBytes))
	tooLargeByAI := send(mediator, "POST /api/agent/messages", agentToken, bodyWith(t, models.MostImages+1, models.MostImageBytes))
	inPrivate := send(mediator, "POST /api/agent/private-messages", agentToken, bodyWith(t, 1, 64<<10))

	// assert
	assert.Equal(t, http.StatusOK, largest.Code)
	assert.Len(t, posted.Images, models.MostImages)
	assert.Len(t, posted.Images[0].Content, models.MostImageBytes)
	assert.Equal(t, "the dialog", posted.Images[0].Description)
	assert.Equal(t, http.StatusRequestEntityTooLarge, tooLarge.Code)
	assert.Equal(t, http.StatusUnprocessableEntity, longText.Code)
	assert.Equal(t, http.StatusOK, byAI.Code)
	assert.Contains(t, byAI.Body.String(), `"images":[{"id":"00000000-0000-0000-0000-000000000000","description":"the dialog"}]`)
	assert.Equal(t, posted.Images, postedByAI.Images)
	assert.Equal(t, http.StatusRequestEntityTooLarge, tooLargeByAI.Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, inPrivate.Code)
}

func TestARefusedImageSaysWhy(t *testing.T) {
	t.Parallel()

	for refusal, wantStatus := range map[error]int{
		models.ErrBadImage:     http.StatusUnprocessableEntity,
		models.ErrNoImageSpace: http.StatusConflict,
	} {
		// arrange
		withReason := fmt.Errorf("%w: the reason", refusal)

		// act
		response := send(mediatorAnswering[commands.PostMessage](commands.PostMessageResult{}, withReason), "POST "+roomPath+"/messages", userToken, bodyWith(t, 1, 1))

		// assert
		assert.Equal(t, wantStatus, response.Code)
		assert.Equal(t, withReason.Error(), detailOf(t, response))
	}
}

func TestAQuestionThatWaitsNamesItsImages(t *testing.T) {
	t.Parallel()

	// arrange
	questionID, imageID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	result := queries.ListOpenQuestionsResult{
		Questions: []models.OpenQuestion{{MessageID: questionID}},
		Images:    map[uuid.UUID][]models.ImageInfo{questionID: {{ID: imageID, Description: "the dialog"}}},
	}

	// act
	response := send(mediatorAnswering[queries.ListOpenQuestions](result, nil), "GET /api/questions", userToken, ``)

	// assert
	assert.Contains(t, response.Body.String(), `"images":[{"id":"`+imageID.String()+`","description":"the dialog"}]`)
}
