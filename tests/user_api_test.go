package tests

import (
	"bytes"
	"net/http"
	"testing"
)

const base = "http://localhost:3000"

func TestCreateUser(t *testing.T) {
	jsonStr := []byte(
		`{"name":"Test", "dob":"2000-11-11"}`,
	)
	res, err := http.Post(
		base+"/users",
		"application/json",
		bytes.NewBuffer(jsonStr),
	)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 &&
		res.StatusCode != 201 {
		t.Error("expected success")
	}
}

func TestGetUser(t *testing.T) {
  res, err := http.Get(base+"/users/2")
  if err != nil {
    t.Fatal(err)
  }
  if res.StatusCode != 200 &&
		res.StatusCode != 201 {
    t.Error("expected success")
  }
}

func TestUpdateUser(t *testing.T) {
  jsonStr := []byte(`{"name":"Updated","dob":"1999-05-10"}`)
  req, err := http.NewRequest(
    http.MethodPut,
    base+"/users/2",
    bytes.NewBuffer(jsonStr),
  )
  if err != nil {
    t.Fatal(err)
  }
  req.Header.Set(
    "Content-Type",
    "application/json",
  )
  client := http.Client{}
  res, err := client.Do(req)
  if err != nil {
    t.Fatal(err)
  }
  if res.StatusCode != 200 &&
		res.StatusCode != 201 {
    t.Error("expected success")
  }
}

func TestDeleteUser(t *testing.T) {
  req, err := http.NewRequest(
    http.MethodDelete,
    base+"/users/2",
    nil,
  )
  if err != nil {
    t.Fatal(err)
  }
  client := http.Client{}
  res, err := client.Do(req)
  if err != nil {
    t.Fatal(err)
  }
  if res.StatusCode != 204 {
    t.Error("expected success")
  }
}

func TestListUsers(t *testing.T) {
  res, err := http.Get(base+"/users?page=1&limit=5")
  if err != nil {
    t.Fatal(err)
  }
  if res.StatusCode != 200 &&
		res.StatusCode != 201 {
    t.Error("expected success")   
  }
}
