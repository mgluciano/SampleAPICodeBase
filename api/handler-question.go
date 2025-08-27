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


func HandlePostQuestion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")
    if(Debug =="true"){log.Print("in HandlePostQuestion")}

    session   := r.FormValue("Authorization")
    csrf          := r.FormValue("csrftoken")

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

    if(Debug =="true"){fmt.Printf("in HandlePostQuestion session=%s\n",session)}

    _, val := core.CheckAuth(session)
    if(val){
      if(Debug =="true"){fmt.Printf("HandlePostQuestion Valid Session %s\n",session)}
      if(core.CheckCSRFToken(csrf,false)){

        id, err := core.AddQuestion(r.FormValue("question"),rad,req)
        if err != nil {
          http.Error(w, http.StatusText(500), 500)
          return
        }
        fmt.Fprintf(w, "%d", id)
      }else{

        if(Debug =="true"){
          fmt.Println( "Bad CheckCSRFToken")
        }
        w.WriteHeader(400)

      }
    }else{
      w.WriteHeader(400)
      fmt.Fprintln(w,"INVALID SESSION")
    }

}
func HandleDeleteQuestion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    //fmt.Fprintf(w, "Adding, Question %s!\n", ps.ByName("ques_id"))
    w.Header().Set("Access-Control-Allow-Origin", "*")
    r.ParseForm()

    session   := r.FormValue("Authorization")
    csrf      := r.FormValue("csrftoken")
    question  := r.FormValue("questionID")
    if(Debug =="true"){log.Printf("in HandleDeleteQuestion ->%s<-\n",question)}

    _, val := core.CheckAuth(session)
    if(val){
      if(Debug =="true"){fmt.Printf("HandleDeleteQuestion Valid Session %s\n",session)}
      if(core.CheckCSRFToken(csrf,false)){
        err := core.DeleteQuestion(question)
        if err != nil {
          http.Error(w, http.StatusText(400), 400)
          return
        }
        core.DeleteQuestionFromAllProfile(question)
      }else{
          if(Debug =="true"){

            fmt.Printf( "Bad CheckCSRFToken->%s<-\n",csrf)

          }
          w.WriteHeader(400)
        }
      }else{
        w.WriteHeader(400)
        fmt.Fprintln(w,"INVALID SESSION")
      }
}

//    Get all questions
func HandleGetQuestion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandlePostQuestion")}

  session   := r.FormValue("Authorization")

  if(Debug =="true"){fmt.Printf("in HandlePostQuestion session=%s\n",session)}

  _, val := core.CheckLogin(session)
  if(val){


      //log.Printf("in HandleGetQuestion for profile ID =%s\n",ps.ByName("profile_id"))
      ques, err := core.GetQuestion()
      if err != nil {
        http.Error(w, http.StatusText(400), 400)
        return
      }
      if(Debug =="true"){log.Print("in HandleGetQuestion\n")}

      jobj,err := json.Marshal(ques)
      fmt.Fprintf(w,"%s",jobj)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}
