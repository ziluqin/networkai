package service

import (
    "fmt"

    "networkai/backend"
    "networkai/constants"
    "networkai/model"

    "github.com/olivere/elastic/v7"
)

func CheckUser(username, password string) (bool, error) {
	//1. business logic: match username & password 
    query := elastic.NewBoolQuery()
    query.Must(elastic.NewTermQuery("username", username))
    query.Must(elastic.NewTermQuery("password", password))

	//2. call backend
    searchResult, err := backend.ESBackend.ReadFromES(query, constants.USER_INDEX)
    if err != nil {
        return false, err
    }

	//3. construct response
    if searchResult.TotalHits() > 0 {
         fmt.Printf("Login as %s\n", username)
        return true, nil
    }

    return false, nil
}

//return: can't only error
// NoSQL --> overwrite the password of the same username --> can't determine if the user is existing or not
// MySQL --> return error if the username(Primary Key) is already existing --> only return error is acceptable
func AddUser(user *model.User) (bool, error) {
	//1. check if the username already exists
    query := elastic.NewTermQuery("username", user.Username)
    searchResult, err := backend.ESBackend.ReadFromES(query, constants.USER_INDEX)
    if err != nil {
        return false, err
    }

    if searchResult.TotalHits() > 0 {
        return false, nil
    }

	//2. if not exists, add the user to ES
    err = backend.ESBackend.SaveToES(user, constants.USER_INDEX, user.Username)
    if err != nil {
        return false, err
    }

	//3. construct response
    fmt.Printf("User is added: %s\n", user.Username)
    return true, nil
}

