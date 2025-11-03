package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/davronbek-atadjanov/go-mongodb-rest-api/models"
	"github.com/julienschmidt/httprouter"
	"gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

type UserController struct {
	session *mgo.Session
}

func NewUserController(s *mgo.Session) *UserController {
	return &UserController{s}
}

func (uc *UserController) GetUser(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	// Implementation for getting a user	
	id := p.ByName("id")

	if !bson.IsObjectIdHex(id) {
		w.WriteHeader(http.StatusNotFound)
	}

	oid := bson.ObjectIdHex(id)

	user := models.User{}

	if err :=	uc.session.DB("go-mongodb-rest-api").C("users").FindId(oid).One(&user){
		w.WriteHeader(http.StatusNotFound)		
		return
	}

	userjson, err := json.Marshal(user)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}			
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)		
	w.Write(userjson)		
}