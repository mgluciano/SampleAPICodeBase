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

//    Get all question Options
func HandleGetProfileOptions(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  if(Debug =="true"){
    log.Println("in HandleGetProfileOptions")
  }

  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")

  pid     := r.FormValue("profile_id")

  if(Debug =="true"){fmt.Printf("in HandleGetProfileOptions pid=%s \n",pid)}

  options, err := core.GetProfileOptions(pid)
  if err != nil {
    http.Error(w, http.StatusText(400), 400)
    return
  }
  if(Debug =="true"){log.Println("in HandleGetQuestionOptions")}

  opts,_ := json.Marshal(options)
  fmt.Fprintf(w,"%s\n",opts)
}
//    Get all question Options
func HandleGetQuestionOptions(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  if(Debug =="true"){
    log.Println("in HandleGetQuestionOptions")
  }

  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")

  session := r.FormValue("Authorization")
  quid     := r.FormValue("question_id")

  if(Debug =="true"){fmt.Printf("in HandleGetQuestionOptions pid=%s session=%s\n",quid,session)}
    // Requires Logged In Villager
  _, val := core.CheckLogin(session)

  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    options, err := core.GetQuestionOptions(quid)
    if err != nil {
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetQuestionOptions")}

    opts,_ := json.Marshal(options)
    fmt.Fprintf(w,"%s\n",opts)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
    return
  }
}
//  Add a Option to a Question ID
func HandlePostQuestionOption(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  fmt.Fprintf(w, "Adding, options for Question ID ->%s!\n", ps.ByName("ques_id"))

  if(Debug =="true"){
    log.Printf("Adding, options for Question ID %s ->%s!\n", ps.ByName("ques_id"),r.FormValue("text"))
  }

  r.ParseForm()
  if(Debug =="true"){
    log.Print("Before Add")
  }
  options, err := core.AddQuestionOptions(ps.ByName("ques_id"),r.FormValue("text"))
  if err != nil {
    http.Error(w, http.StatusText(500), 500)
    return
  }
  opts,_ := json.Marshal(options)
  fmt.Fprintf(w,"test2 %+s\n",opts)

}
//    Remove question from Options
func HandleDeleteQuestionOption(w http.ResponseWriter, r *http.Request, ps httprouter.Params)  {
    fmt.Fprintf(w, "Adding, Question %s!\n", ps.ByName("option_id"))
    err :=core.DeleteQuestionOptions(ps.ByName("option_id"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)

    }

}
