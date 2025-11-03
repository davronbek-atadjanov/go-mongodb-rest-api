package main

import (
	"net/http"

	"github.com/davronbek-atadjanov/go-mongodb-rest-api/controllers"
	"github.com/julienschmidt/httprouter"
	"gopkg.in/mgo.v2"
)

func main() {
	r := httprouter.New()
	uc := controllers.NewUserController(getSession())
	r.GET("/users/:id", uc.GetUser)
	r.POST("/users", uc.CreateUser)
	r.DELETE("/users/:id", uc.DeleteUser)
	r.PUT("/users/:id", uc.UpdateUser)	
	panic(http.ListenAndServe(":8080", r))
}

func getSession() *mgo.Session {
	s, err := mgo.Dial("mongodb://localhost:27107")

	if err != nil {
		panic(err)
	}

	return s
}