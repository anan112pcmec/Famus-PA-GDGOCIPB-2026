package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"Murot-pa/core-api/internal/request"
	pg_models "Murot-pa/core-api/internal/storage/postgres/models"
)

func (s *Server) patchUserSettingCBA(d *pg_models.UserSettings) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) patchUserConstraintPromptCBA(d *pg_models.UserConstraintPrompt) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) putPrivacyRelationExclusionCBA(d *pg_models.PrivacyRelationExclusion) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPut, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) deletePrivacyRelationExclusionCBA(d *pg_models.PrivacyRelationExclusion) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodDelete, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) putChatEntitiesCBA(d *pg_models.ChatEntities) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPut, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) patchChatEntitiesCBA(d *pg_models.ChatEntities) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) deleteChatEntitiesCBA(d *pg_models.ChatEntities) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodDelete, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) putScheduledChatsCBA(d *pg_models.ScheduledChat) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPut, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) patchScheduledChatsCBA(d *pg_models.ScheduledChat) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) deleteScheduledChatsCBA(d *pg_models.ScheduledChat) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodDelete, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) patchUserAICredentialCBA(d *pg_models.UserAICredential) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) patchUsersCBA(d *pg_models.Users) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) deleteUsersCBA(d *pg_models.Users) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodDelete, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) putModelRateLimitCBA(d *pg_models.ModelRateLimit) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPut, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) patchModelRateLimitCBA(d *pg_models.ModelRateLimit) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed, Implemented

func (s *Server) deleteModelRateLimitCBA(d *pg_models.ModelRateLimit) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodDelete, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed

func (s *Server) patchUserModelPreferenceCBA(d *pg_models.UserModelPreference) {
	konteks, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()
	var buff_ *http.Response
	status := request.SendJSONRequest(konteks, http.MethodPatch, request.BuildURL(d.BotWhatsappEndpointName()), *d, buff_)
	fmt.Printf("Status Request %v, request payload: %v", status, d)
} // Passed
