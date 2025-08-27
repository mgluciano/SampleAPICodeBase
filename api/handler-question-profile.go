package api
import (
//	  "io/ioutil"
    "fmt"
    "log"
    "encoding/json"
    "github.com/julienschmidt/httprouter"
    "net/http"
    "github.com/thevillage/villageplaning/core"
//    "log"
)


//
//    Get all questions Assosiated to a Profile ID
//
func HandleGetQuestionByProfile(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    if(Debug =="true"){
      log.Println("in HandleGetQuestionByProfile")
    }

    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")

    session := r.FormValue("Authorization")
    pid     := r.FormValue("profile_id")

    if(Debug =="true"){fmt.Printf("in HandleGetQuestionByProfile pid=%s session=%s\n",pid,session)}
      // Requires Logged In Villager
    _, val := core.CheckLogin(session)

    if(val){
      if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
      ques, err := core.GetQuestionProfile(pid)
      if err != nil {
        http.Error(w, http.StatusText(400), 400)
        return
      }
      qs,err := json.Marshal(ques)
      fmt.Fprintf(w,"%+s\n",qs)
      return
    }else{
      w.WriteHeader(400)
      fmt.Fprintln(w,"INVALID SESSION")
      return
    }



}
/*
//  Add a question to a particular profile ID
func HandleAddQuestionWithProfile(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    fmt.Fprintf(w, "Adding, Question %s!\n", ps.ByName("profile_id"))

    r.ParseForm()

    // Change Bool To TinyInt
    rad :=0
    if (r.FormValue("radio") =="true"){
      rad=1
    }
    // Change Bool To TinyInt
    req:=0
    if (r.FormValue("required") =="true"){
      req=1
    }

     id, err := core.AddQuestion(r.FormValue("question"),rad,req)
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    core.Insert_questionprofile(ps.ByName("profile_id") , id)


}
//
//    Add question from profile
//
func HandleAddQuestionToProfle(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    //fmt.Fprintf(w, "Adding, Question %s! to Profile %s\n",ps.ByName("ques_id"), ps.ByName("profile_id"))

    err := core.Insert_questionprofile(ps.ByName("profile_id"),ps.ByName("ques_id"))
    if err != nil {
        http.Error(w, http.StatusText(500), 500)
        return
    }

}
//
//    Remove question from profile
//
func HandleDeleteQuestionProfile(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    fmt.Fprintf(w, "Adding, Question %s!\n", ps.ByName("profile_id"))
    err :=core.Delete_questionprofile(ps.ByName("profile_id"),ps.ByName("ques_id"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }

}
*/
