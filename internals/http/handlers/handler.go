package handlers

import (
	"log/slog"
	"net/http"
	"time"

	rentv1 "github.com/nhassl3/rentsystem_api/generated/go/rentsystem"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type Handler struct {
	log     *slog.Logger
	Client  rentv1.RentSystemClient
	Timeout time.Duration
}

func NewHandler(log *slog.Logger, conn *grpc.ClientConn, timeout time.Duration) *Handler {
	return &Handler{
		log:     log,
		Client:  rentv1.NewRentSystemClient(conn),
		Timeout: timeout,
	}
}

func (h *Handler) WriteJSON(w http.ResponseWriter, status int, data []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		h.log.Error("failed to write response", slog.Any("error", err))
	}
}

func (h *Handler) WriteError(w http.ResponseWriter, status int, message string) {
	h.WriteJSON(w, status, []byte("{ \"error\": \""+message+"\"}"))
}

func (h *Handler) ConvertToJson(protoMessage proto.Message) ([]byte, error) {
	marshaler := protojson.MarshalOptions{
		EmitUnpopulated: true,
	}

	jsonData, err := marshaler.Marshal(protoMessage)
	if err != nil {
		return nil, err
	}

	return jsonData, nil
}

func (h *Handler) HandleError(w http.ResponseWriter, err error, defaultMsg string) {
	defaultMsg = defaultMsg + ": " + err.Error()
	st, ok := status.FromError(err)
	if !ok {
		h.WriteError(w, http.StatusInternalServerError, defaultMsg)
		return
	}

	switch st.Code() {
	case codes.NotFound:
		h.WriteError(w, http.StatusNotFound, st.Message())
	case codes.InvalidArgument:
		h.WriteError(w, http.StatusBadRequest, st.Message())
	case codes.AlreadyExists:
		h.WriteError(w, http.StatusConflict, st.Message())
	default:
		h.WriteError(w, http.StatusInternalServerError, defaultMsg)
	}
}
