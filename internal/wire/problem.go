package wire

import "strings"

// Problem is how the server says why it refused a request, as in RFC 9457.
type Problem struct {
	Detail string `json:"detail"`
	// Errors is what is wrong with the request, if there is more to say.
	Errors []Mistake `json:"errors"`
}

// Mistake is one thing that is wrong with a request.
type Mistake struct {
	Message string `json:"message"`
	// Location is where it is, like "body.name".
	Location string `json:"location"`
}

// Text is the problem in one line, or empty if it says nothing.
func (problem Problem) Text() string {
	if len(problem.Errors) == 0 {
		return problem.Detail
	}

	mistakes := make([]string, 0, len(problem.Errors))

	for _, mistake := range problem.Errors {
		if mistake.Location == "" {
			mistakes = append(mistakes, mistake.Message)
			continue
		}

		mistakes = append(mistakes, mistake.Location+": "+mistake.Message)
	}

	return problem.Detail + ": " + strings.Join(mistakes, ", ")
}
