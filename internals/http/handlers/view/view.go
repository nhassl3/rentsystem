package view

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/nhassl3/rentsystem/internals/http/handlers"
	rentv1 "github.com/nhassl3/rentsystem_api/generated/go/rentsystem"
)

type GetHandler struct {
	*handlers.Handler
}

func NewGetHandler(handler *handlers.Handler) *GetHandler {
	return &GetHandler{
		Handler: handler,
	}
}

func (h *GetHandler) ListCars(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.Handler.Timeout)
	defer cancel()

	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 64)
	offsetParam, _ := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	// TODO: category id and search filter
	//categoryID, _ := strconv.ParseUint(r.URL.Query().Get("category_id"), 10, 64)
	//categoryName := r.URL.Query().Get("category_name")
	//search := r.URL.Query().Get("search")

	var offset int64
	if offsetParam > 0 {
		offset = offsetParam
	} else if page > 0 {
		if limit == 0 {
			limit = 6
		}
		offset = (page - 1) * limit
	}

	if limit == 0 {
		limit = 6
	}

	if limit != 3 && limit != 6 && limit != 9 && limit != 12 && limit != 15 {
		if limit < 3 {
			limit = 3
		} else if limit < 6 {
			limit = 6
		} else if limit < 9 {
			limit = 9
		} else if limit < 12 {
			limit = 12
		} else {
			limit = 15
		}
	}

	var in *rentv1.ListRequest
	in = &rentv1.ListRequest{
		Offset: offset,
		Limit:  limit,
	}

	resp, err := h.Handler.Client.List(ctx, in)
	if err != nil {
		h.Handler.HandleError(w, err, "failed to list cars")
		return
	}

	cars, err := h.Handler.ConvertToJson(resp)
	if err != nil {
		h.Handler.HandleError(w, err, "failed to marshall list cars")
		return
	}

	h.Handler.WriteJSON(w, http.StatusOK, cars)
}

func (h *GetHandler) GetCar(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.Handler.Timeout)
	defer cancel()

	idStr := strings.TrimPrefix(r.URL.Path, "/api/car/")

	var in *rentv1.GetRequest
	if id, err := strconv.ParseInt(idStr, 10, 64); err == nil {
		in = &rentv1.GetRequest{
			Identifier: &rentv1.GetRequest_Id{Id: id},
		}
	} else {
		in = &rentv1.GetRequest{
			Identifier: &rentv1.GetRequest_Name{Name: idStr},
		}
	}

	resp, err := h.Handler.Client.Get(ctx, in)
	if err != nil {
		h.Handler.HandleError(w, err, "failed to get car")
		return
	}

	car, err := h.Handler.ConvertToJson(resp)
	if err != nil {
		h.Handler.HandleError(w, err, "failed to marshall list cars")
		return
	}

	h.WriteJSON(w, http.StatusOK, car)
}
