package crud

import (
	"net/http"

	"github.com/AstroSynapseLab/sdk/rest"
)

// compile time checks
var _ rest.RestHandler = Controller[any]{}
var _ rest.RestHandler = (*Controller[any])(nil)

type Controller[T any] struct {
	rest.Controller
	Repository Repository[T]
}

func NewController[T any](router *rest.Router, repo Repository[T]) Controller[T] {
	return Controller[T]{
		Controller: rest.New(router),
		Repository: repo,
	}
}

func (ctrl Controller[T]) Create(session *rest.Session) {
	var record T

	err := session.JsonDecode(&record)
	if err != nil {
		session.SetStatus(http.StatusBadRequest)
		return
	}

	newRecord, err := ctrl.Repository.Create(record)
	if err != nil {
		session.SetStatus(http.StatusInternalServerError)
		return
	}

	session.JsonResponse(http.StatusCreated, newRecord)
}

func (ctrl Controller[T]) ReadAll(session *rest.Session) {
	records, err := ctrl.Repository.ReadAll()
	if err != nil {
		session.SetStatus(http.StatusInternalServerError)
		return
	}

	session.JsonResponse(http.StatusOK, records)
}

func (ctrl Controller[T]) Read(session *rest.Session) {
	record, err := ctrl.Repository.Read(session.GetID())
	if err != nil {
		session.JsonResponse(http.StatusNotFound, nil)
		return
	}

	session.JsonResponse(http.StatusOK, record)
}

func (ctrl Controller[T]) Update(session *rest.Session) {
	var record T

	err := session.JsonDecode(&record)
	if err != nil {
		session.SetStatus(http.StatusBadRequest)
		return
	}

	updatedRecord, err := ctrl.Repository.Update(session.GetID(), record)
	if err != nil {
		session.SetStatus(http.StatusInternalServerError)
		return
	}

	session.JsonResponse(http.StatusOK, updatedRecord)
}

func (ctrl Controller[T]) Destroy(session *rest.Session) {
	err := ctrl.Repository.Delete(session.GetID())
	if err != nil {
		session.Response.WriteHeader(http.StatusInternalServerError)
		return
	}

	session.Response.WriteHeader(http.StatusOK)
}
