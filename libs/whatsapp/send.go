package whatsapp

import (
	"context"
	"errors"
	"net/http"
	"strconv"
)

// MediaKind is the kind of file a media header carries.
type MediaKind string

// The kinds of a media header.
const (
	MediaImage    MediaKind = "image"
	MediaVideo    MediaKind = "video"
	MediaDocument MediaKind = "document"
)

// Media is the file of a media header, which Meta downloads from the link.
type Media struct {
	Kind MediaKind
	Link string
}

// Parameter is the value of one template variable. Name is set for a template of the NAMED
// parameter format and empty for a POSITIONAL one, whose values go in the order of the numbers.
type Parameter struct {
	Name string
	Text string
}

// URLButton fills the variable of a URL button. Index is the button's position in the template's
// buttons, from 0.
type URLButton struct {
	Index  int
	Suffix Parameter
}

// TemplateMessage is a marketing template to send to a phone number with the values of its
// variables. At most one of HeaderText and HeaderMedia is set.
type TemplateMessage struct {
	To       string
	Name     string
	Language string

	HeaderText  *Parameter
	HeaderMedia *Media
	Body        []Parameter
	URLButtons  []URLButton
}

// SentMessage is Meta's acceptance of a message. Delivery is reported by status webhooks.
type SentMessage struct {
	// ID is the WhatsApp message id the status webhooks name.
	ID string
	// WaID is the WhatsApp user id Meta resolved the phone number to.
	WaID string
	// Status is the pacing status of a template that is being paced, else empty.
	Status string
}

type sendBody struct {
	MessagingProduct string       `json:"messaging_product"`
	RecipientType    string       `json:"recipient_type"`
	To               string       `json:"to"`
	Type             string       `json:"type"`
	Template         sendTemplate `json:"template"`
}

type sendTemplate struct {
	Name       string          `json:"name"`
	Language   sendLanguage    `json:"language"`
	Components []sendComponent `json:"components,omitempty"`
}

type sendLanguage struct {
	Code string `json:"code"`
}

type sendComponent struct {
	Type       string          `json:"type"`
	SubType    string          `json:"sub_type,omitempty"`
	Index      string          `json:"index,omitempty"`
	Parameters []sendParameter `json:"parameters"`
}

type sendParameter struct {
	Type          string     `json:"type"`
	ParameterName string     `json:"parameter_name,omitempty"`
	Text          string     `json:"text,omitempty"`
	Image         *mediaLink `json:"image,omitempty"`
	Video         *mediaLink `json:"video,omitempty"`
	Document      *mediaLink `json:"document,omitempty"`
}

type mediaLink struct {
	Link string `json:"link"`
}

func textParameter(p Parameter) sendParameter {
	return sendParameter{Type: "text", ParameterName: p.Name, Text: p.Text}
}

func mediaParameter(media Media) (sendParameter, error) {
	link := &mediaLink{Link: media.Link}
	p := sendParameter{Type: string(media.Kind)}
	switch media.Kind {
	case MediaImage:
		p.Image = link
	case MediaVideo:
		p.Video = link
	case MediaDocument:
		p.Document = link
	default:
		return sendParameter{}, errors.New("whatsapp: unknown kind of media header")
	}
	return p, nil
}

func (m TemplateMessage) components() ([]sendComponent, error) {
	var out []sendComponent
	switch {
	case m.HeaderText != nil && m.HeaderMedia != nil:
		return nil, errors.New("whatsapp: a template has one header, text or media")
	case m.HeaderText != nil:
		out = append(out, sendComponent{Type: "header", Parameters: []sendParameter{textParameter(*m.HeaderText)}})
	case m.HeaderMedia != nil:
		media, err := mediaParameter(*m.HeaderMedia)
		if err != nil {
			return nil, err
		}
		out = append(out, sendComponent{Type: "header", Parameters: []sendParameter{media}})
	}
	if len(m.Body) > 0 {
		body := sendComponent{Type: "body"}
		for _, p := range m.Body {
			body.Parameters = append(body.Parameters, textParameter(p))
		}
		out = append(out, body)
	}
	for _, button := range m.URLButtons {
		out = append(out, sendComponent{
			Type: "button", SubType: "url", Index: strconv.Itoa(button.Index),
			Parameters: []sendParameter{textParameter(button.Suffix)},
		})
	}
	return out, nil
}

// SendTemplate sends a marketing template from the business phone number, on the marketing
// messages endpoint. It never calls /messages: Meta refuses a template of another category.
//
// An *APIError is Meta's refusal. A *TransportError or a *ResponseError leaves unknown whether Meta
// accepted the message, as does an *APIError with a 5xx Status.
func (c *Client) SendTemplate(ctx context.Context, token, phoneNumberID string, message TemplateMessage) (SentMessage, error) {
	components, err := message.components()
	if err != nil {
		return SentMessage{}, err
	}
	var answer struct {
		Contacts []struct {
			WaID string `json:"wa_id"`
		} `json:"contacts"`
		Messages []struct {
			ID     string `json:"id"`
			Status string `json:"message_status"`
		} `json:"messages"`
	}
	err = c.do(ctx, call{
		method: http.MethodPost, token: token, id: phoneNumberID, edge: "marketing_messages",
		json: sendBody{
			MessagingProduct: "whatsapp", RecipientType: "individual", To: message.To, Type: "template",
			Template: sendTemplate{Name: message.Name, Language: sendLanguage{Code: message.Language}, Components: components},
		},
	}, &answer)
	if err != nil {
		return SentMessage{}, err
	}
	if len(answer.Messages) == 0 || answer.Messages[0].ID == "" {
		return SentMessage{}, &ResponseError{Status: http.StatusOK, Err: errors.New("the answer names no message")}
	}
	sent := SentMessage{ID: answer.Messages[0].ID, Status: answer.Messages[0].Status}
	if len(answer.Contacts) > 0 {
		sent.WaID = answer.Contacts[0].WaID
	}
	return sent, nil
}
