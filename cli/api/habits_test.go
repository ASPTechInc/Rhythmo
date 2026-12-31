// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package api

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/model"
)

func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.String() {
		case "GET /api/habits":
			fmt.Fprint(w, `[{"id":1,"name":"Read","streak":3,"lastDone":"2026-12-29","reminder":null}]`)
		case "PUT /api/habits/1/done?date=2026-12-30":
			fmt.Fprint(w, `{"id":1,"name":"Read","streak":4}`)
		case "PUT /api/habits/1":
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"category":""}` { // Only the changed field, even when empty
				t.Errorf("update sent %s", body)
			}
			fmt.Fprint(w, `{"id":1,"name":"Read"}`)
		case "POST /api/habits/import":
			fmt.Fprint(w, `{"imported":1,"skipped":2}`)
		case "POST /api/habits":
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"id":2,"name":"Run"}`)
		case "DELETE /api/habits/1":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"status":404,"detail":"No habit has the ID 9."}`)
		}
	}))
	defer server.Close()
	c := Client{BaseURL: server.URL + "/"}

	habits, err := c.Habits()
	if err != nil || len(habits) != 1 || habits[0].LastDone != "2026-12-29" {
		t.Errorf("Habits() = %v, %v", habits, err)
	}
	habit, err := c.MarkDone(1, time.Date(2026, 12, 30, 23, 0, 0, 0, time.Local))
	if err != nil || habit.Streak != 4 {
		t.Errorf("MarkDone() = %v, %v", habit, err)
	}
	if _, err := c.Update(1, map[string]string{"category": ""}); err != nil {
		t.Errorf("Update() = %v", err)
	}
	if habit, err := c.Add(model.Habit{Name: "Run"}); err != nil || habit.ID != 2 {
		t.Errorf("Add() = %v, %v", habit, err)
	}
	if result, err := c.Import(model.NewBackup(nil)); err != nil || result != (model.ImportResult{Imported: 1, Skipped: 2}) {
		t.Errorf("Import() = %v, %v", result, err)
	}
	if err := c.Delete(1); err != nil {
		t.Errorf("Delete(1) = %v", err)
	}
	if err := c.Delete(9); err == nil || !strings.Contains(err.Error(), "No habit") {
		t.Errorf("Delete(9) = %v, want the server's message", err)
	}
}

func TestClientReportsProblems(t *testing.T) {
	for body, want := range map[string]string{"<html>": "could not read", "": "could not read"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		if _, err := (Client{BaseURL: server.URL}).Habits(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("answer %q: %v", body, err)
		}
		server.Close()
		if _, err := (Client{BaseURL: server.URL}).Habits(); err == nil || !strings.Contains(err.Error(), "could not reach") {
			t.Errorf("server stopped: %v", err)
		}
	}
}

func TestClientExplainsOtherServers(t *testing.T) {
	// For example a proxy's error page, which has no 'detail'
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "<html>Bad gateway</html>", http.StatusBadGateway)
	}))
	defer server.Close()
	if _, err := (Client{BaseURL: server.URL}).Habits(); err == nil || !strings.Contains(err.Error(), "502") {
		t.Errorf("got %v, want the status", err)
	}
	if _, err := (Client{BaseURL: "http://bad address"}).Habits(); err == nil {
		t.Error("an address that is not valid should fail")
	}
}
