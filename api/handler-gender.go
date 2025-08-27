package api
import (

    "fmt"
    //"log"
    "encoding/json"
    "github.com/julienschmidt/httprouter"
    "net/http"
    "github.com/thevillage/villageplaning/core"
//    "log"
)
func HandleGetGender(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    gens, err := core.GetGender()
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    if(Debug =="true"){fmt.Print("in HandleGetGender")}

    jobj,err := json.Marshal(gens)
    fmt.Fprintf(w,"%s",jobj)

}
func HandlePostGender(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    if(Debug =="true"){fmt.Printf("Adding, gender %s!\n", ps.ByName("gender"))}

    gens, err := core.PostGender(ps.ByName("gender"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    gobj,err := json.Marshal(gens)
    fmt.Fprintf(w,"%s",gobj)

}
func HandleDeleteGender(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    if(Debug =="true"){fmt.Printf("Deleting, gender %s!\n", ps.ByName("gender"))}

    gens, err := core.DeleteGender(ps.ByName("gender"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    gobj,err := json.Marshal(gens)
    fmt.Fprintf(w,"%s",gobj)

}
