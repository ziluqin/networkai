package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"

	"networkai/model"
	"networkai/service"

	"github.com/pborman/uuid"

    jwt "github.com/form3tech-oss/jwt-go"

    "github.com/gorilla/mux"
)

var (
    mediaTypes = map[string]string{
        ".jpeg": "image",
        ".jpg":  "image",
        ".gif":  "image",
        ".png":  "image",
        ".mov":  "video",
        ".mp4":  "video",
        ".avi":  "video",
        ".flv":  "video",
        ".wmv":  "video",
    }
)


func uploadHandler(w http.ResponseWriter, r *http.Request) {
	//handle request & construct response
    // Parse from body of request to get a json object.
    fmt.Println("Received one upload request")

	//step1: process request: json string --> post object
	// decoder to Object p
    // decoder := json.NewDecoder(r.Body)
    // var p model.Post
    // if err := decoder.Decode(&p); err != nil {
    //     panic(err)
    // }

    //obtain the username from the token, not from the request url
    token := r.Context().Value("user")
    claims := token.(*jwt.Token).Claims
    username := claims.(jwt.MapClaims)["username"]

    p := model.Post{
        Id:      uuid.New(),
        User:    username.(string),
        Message: r.FormValue("message"),
    }

	//step2: call service layer to process the post object
	file, header, err := r.FormFile("media_file")
    if err != nil {
        http.Error(w, "Media file is not available", http.StatusBadRequest)
        fmt.Printf("Media file is not available %v\n", err)
        return
    }

    suffix := filepath.Ext(header.Filename)
    if t, ok := mediaTypes[suffix]; ok {
        p.Type = t
    } else {
        p.Type = "unknown"
    }

    err = service.SavePost(&p, file)
    if err != nil {
        http.Error(w, "Failed to save post to backend", http.StatusInternalServerError)
        fmt.Printf("Failed to save post to backend %v\n", err)
        return
    }


    //step3: construct response and send it back to client
    fmt.Println("Post is saved successfully.")
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Println("Received one request for search")
    //define response type: JSON
    w.Header().Set("Content-Type", "application/json")

    //1. process request: URL -> user, keywords
    user := r.URL.Query().Get("user")
    keywords := r.URL.Query().Get("keywords")

	//2. call service layer to process the request
    var posts []model.Post
    var err error
    if user != "" {
        posts, err = service.SearchPostsByUser(user)
    } else {
        posts, err = service.SearchPostsByKeywords(keywords)
    }

    if err != nil {
        http.Error(w, "Failed to read post from backend", http.StatusInternalServerError)
        fmt.Printf("Failed to read post from backend %v.\n", err)
        return
    }

    js, err := json.Marshal(posts)
    if err != nil {
        http.Error(w, "Failed to parse posts into JSON format", http.StatusInternalServerError)
        fmt.Printf("Failed to parse posts into JSON format %v.\n", err)
        return
    }

	//3. construct response and send it back to client
    // []model.Post --> JSON string
    w.Write(js)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Println("Received one request for delete")

    token := r.Context().Value("user")
    claims := token.(*jwt.Token).Claims
    username := claims.(jwt.MapClaims)["username"].(string)
    id := mux.Vars(r)["id"]

    if err := service.DeletePost(id, username); err != nil {
        http.Error(w, "Failed to delete post from backend", http.StatusInternalServerError)
        fmt.Printf("Failed to delete post from backend %v\n", err)
        return
    }
    fmt.Println("Post is deleted successfully")
}
