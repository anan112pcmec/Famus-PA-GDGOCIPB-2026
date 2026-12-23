package websocket

import (
	"encoding/json"
	"net/http"

	"github.com/gofiber/contrib/websocket"
)

func ConnEventCodePairing(c *websocket.Conn, payload any) int {
	raw, err := json.Marshal(WsFromApplicationRequest{
		Event:   EventCodePairing,
		Payload: payload,
	})
	if err != nil {
		return http.StatusInternalServerError
	}
	if err := c.WriteMessage(websocket.TextMessage, raw); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func ConnEventSessionStatus(c *websocket.Conn, payload any) int {
	raw, err := json.Marshal(WsFromApplicationRequest{
		Event:   EventSessionStatus,
		Payload: payload,
	})
	if err != nil {
		return http.StatusInternalServerError
	}
	if err := c.WriteMessage(websocket.TextMessage, raw); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func ConnEventUnpaired(c *websocket.Conn, payload any) int {
	raw, err := json.Marshal(WsFromApplicationRequest{
		Event:   EventUnpaired,
		Payload: payload,
	})
	if err != nil {
		return http.StatusInternalServerError
	}
	if err := c.WriteMessage(websocket.TextMessage, raw); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func ConnEventLLMCredential(c *websocket.Conn, payload any) int {
	raw, err := json.Marshal(WsFromApplicationRequest{
		Event:   EventLLMCredential,
		Payload: payload,
	})
	if err != nil {
		return http.StatusInternalServerError
	}
	if err := c.WriteMessage(websocket.TextMessage, raw); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func ConnEventNRT(c *websocket.Conn, payload any) int {
	raw, err := json.Marshal(WsFromApplicationRequest{
		Event:   EventNRT,
		Payload: payload,
	})
	if err != nil {
		return http.StatusInternalServerError
	}
	if err := c.WriteMessage(websocket.TextMessage, raw); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func ConnEventSendFailed(c *websocket.Conn, payload any) int {
	raw, err := json.Marshal(WsFromApplicationRequest{
		Event:   EventSendFailed,
		Payload: payload,
	})
	if err != nil {
		return http.StatusInternalServerError
	}
	if err := c.WriteMessage(websocket.TextMessage, raw); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

func ConnEventSendResult(c *websocket.Conn, payload any) int {
	raw, err := json.Marshal(WsFromApplicationRequest{
		Event:   EventSendResult,
		Payload: payload,
	})
	if err != nil {
		return http.StatusInternalServerError
	}
	if err := c.WriteMessage(websocket.TextMessage, raw); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
