package api

import (
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/thevillage/villageplaning/core"
)

func HandlerPostVideo(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	r.ParseForm()

	session := r.Header.Get("Authorization")
	_, val := core.CheckAuth(session)
	if ! val {
		http.Error(w, "No Admin Access", http.StatusForbidden)
		return
	}

	slug := RemoveSpaces(r.FormValue("slug"))
	if len(slug) < 4 {
		http.Error(w, "Invalid Video", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	id, err = core.PostVideo(id, slug)
	JSONResponse(w, id, err)
}

func HandlerListVideo(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	slugs, err := core.ListVideo()
	JSONResponse(w, slugs, err)
}

func HandlerListVideoSlugs(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	slugs, err := core.ListVideoSlugs()
	JSONResponse(w, slugs, err)
}

func HandlerDeleteVideo(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	r.ParseForm()

  	session := r.Header.Get("Authorization")
	_, val := core.CheckAuth(session)
	if ! val {
		http.Error(w, "No Admin Access", http.StatusForbidden)
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	err = core.DeleteVideo(id)
	JSONResponse(w, id, err)
}