package main

import (
	"net/http"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /subscriptions", app.createSubscriptionHandler)
	mux.HandleFunc("GET /subscriptions", app.listSubscriptionsHandler)
	mux.HandleFunc("GET /subscriptions/{id}", app.getSubscriptionHandler)
	mux.HandleFunc("DELETE /subscriptions/{id}", app.deleteSubscriptionHandler)
	mux.HandleFunc("PATCH /subscriptions/{id}", app.updateSubscriptionHandler)

	return mux
}
