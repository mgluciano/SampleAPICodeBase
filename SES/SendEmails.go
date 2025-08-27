package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"strings"
	"time"

	//go get -u github.com/aws/aws-sdk-go
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ses"
	"github.com/thevillage/villageplaning/core"
)

const (

    TemplateDir = "/home/ec2-user/thevillage/villageplaning/SES/";
    EmailTemplate = TemplateDir+"v-emailTemplate.html";
    emailVerificationContent = TemplateDir+"email_validation.html"
    resetPasswordContent = TemplateDir+"reset_password.html"
    //EmailTemplate = TemplateDir+"v-emailTemplate.html";
    // This address must be verified with Amazon SES.
    Sender = "inquiry@thecaringvillage.org"

    // Default Recipient   -- NOT USED
    Recipient = "mgluciano06@gmail.com"

    // Specify a configuration set. To use a configuration
    // set, comment the next line and line 92.
    ConfigurationSet = "VillagePostOffice"

    // The DEFAULT HTML body for the email. IF TEMPLATE NOT DEFINED
    HtmlBody =  "<h1>The Carring Village Email Test</h1><p></br><b>Template To Follow</b></p> " +
                "</br></br><h3>Amazon SES Test Email (AWS SDK for Go)</h3> "+
                "<p>This email was sent with: " +
                "<a href='https://aws.amazon.com/ses/'>Amazon SES</a> using the " +
                "<a href='https://aws.amazon.com/sdk-for-go/'>AWS SDK for Go</a>.</p>"

    //The email body for recipients with non-HTML email clients.
    TextBody = "This email was sent with Amazon SES using the AWS SDK for Go."

    // The character encoding for the email.
    CharSet = "UTF-8"


)
var (
  // GEt Domain from Enviroment Variables.
  domain = os.Getenv("Domain")
)



func main() {
  t :=time.Now()

  log.Printf("\nChecking For Emails %s\n",t.Format(time.RFC3339))

  if core.DbR == nil {
    log.Printf("InitDB")
    core.InitDB();
  }
  SendVerificationEmails()
  SendPasswordResetEmails()

}

func SendVerificationEmails ()(){

   sql := `SELECT email,id
      FROM email_preferences 
      WHERE verified IS NULL 
        AND email NOT LIKE 'Test%thecaringvillage.com'
        AND email IS NOT NULL 
        AND email != ''`
        
    rows, err := core.DbR.Query(sql)

    if err != nil {
        //return nil, err
        log.Print("Error Getting Emails error\n")
    }
    defer rows.Close()

  //    ques := make([]*Question, 0)
    var (
      email string
      id int64
    )
    for rows.Next() {
  //      q := new(Question)
        err := rows.Scan(&email,&id)
        log.Printf("in GetEmails\n")
        if err != nil {
            //return nil, err
        }
        fmt.Printf("email=%s id=%d\n",email,id)
        //ques = append(ques, q)
        emailBody, err2 := LoadTemplate(EmailTemplate, emailVerificationContent, email)
        if err != nil {
            log.Printf("Could not Load EmailTemplate Error = %v\n", err2)
            return
        }
        _, err = SendEmail(email,"The Village Email Verification",emailBody);
        if err != nil {
          log.Printf("Could not Send Email  Error = %v\n", err)
          return
        }
        _, err = core.VerificationEmailSent(email)
        if err = rows.Err(); err != nil {
            log.Printf("Could Not Set Vericication Email Sent Attribute Error = %v\n", err)
            return
        }
        fmt.Printf("After SendEmail\t email=%s id=%d\n",email,id)
    }
    //return ques, nil

}

func SendPasswordResetEmails ()(){

   sql := `SELECT u.email,rup.id
      FROM reset_user_password rup,users u
      WHERE rup.email_sent <1 AND u.id=rup.user_id`
    rows, err := core.DbR.Query(sql)

    if err != nil {
        //return nil, err
        log.Printf("Error Getting Emails error %v\n",err)
    }
    defer rows.Close()

  //    ques := make([]*Question, 0)
    var (
      email string
      id int64
    )
    for rows.Next() {
  //      q := new(Question)
        err := rows.Scan(&email,&id)
        log.Printf("in GetEmails\n")
        if err != nil {
            //return nil, err
        }
        fmt.Printf("email=%s id=%d\n",email,id)
        //ques = append(ques, q)
        emailBody, err2 := LoadTemplate(EmailTemplate,resetPasswordContent,email)
        if err != nil {
            log.Printf("Could not Load EmailTemplate Error = %v\n", err2)
            return
        }
        _, err = SendEmail(email,"The Village Password Reset",emailBody);
        if err != nil {
            return
        }
        _, err2 = core.PasswordResetEmailSent(email)
        if err2 = rows.Err(); err != nil {
            log.Printf("Error = %v\n", err2)
            return
        }
        fmt.Printf("After SendEmail\t email=%s id=%d\n",email,id)
    }
    //return ques, nil

}

func SendEmail (email string, emailSubject string, emailBody string) (int,error) {
  // Create a new session in the us-east-1 region.
  sess, _ := session.NewSession(&aws.Config{
      Region:aws.String("us-east-1")},
  )
  // Load Email Template from the EmailTemplate Directory

  if(emailBody ==""){
    emailBody=HtmlBody
  }
  // Create an SES session.
  svc := ses.New(sess)

  // Assemble the email.
  input := &ses.SendEmailInput{
      Destination: &ses.Destination{
          CcAddresses: []*string{
          },
          ToAddresses: []*string{
              aws.String(email),
          },
      },
      Message: &ses.Message{
          Body: &ses.Body{
              Html: &ses.Content{
                  Charset: aws.String(CharSet),
                  Data:    aws.String(emailBody),
              },
              Text: &ses.Content{
                  Charset: aws.String(CharSet),
                  Data:    aws.String(TextBody),
              },
          },
          Subject: &ses.Content{
              Charset: aws.String(CharSet),
              Data:    aws.String(emailSubject),
          },
      },
      Source: aws.String(Sender),
          // Uncomment to use a configuration set
          //ConfigurationSetName: aws.String(ConfigurationSet),
  }

  // Attempt to send the email.
  result, err := svc.SendEmail(input)
  fmt.Println(result)
  // Display error messages if they occur.
  if err != nil {
      if aerr, ok := err.(awserr.Error); ok {
          switch aerr.Code() {
          case ses.ErrCodeMessageRejected:
              fmt.Println(ses.ErrCodeMessageRejected, aerr.Error())
          case ses.ErrCodeMailFromDomainNotVerifiedException:
              fmt.Println(ses.ErrCodeMailFromDomainNotVerifiedException, aerr.Error())
          case ses.ErrCodeConfigurationSetDoesNotExistException:
              fmt.Println(ses.ErrCodeConfigurationSetDoesNotExistException, aerr.Error())
          default:
              fmt.Println(aerr.Error())
          }
      } else {
          // Print the error, cast err to awserr.Error to get the Code and
          // Message from an error.
          fmt.Println(err.Error())
      }

      return 1, err
  }

  fmt.Println("Email Sent to address: ", email)
//  fmt.Println(result)

  //fmt.Printf("Email Sent to address:%s \t With ID %d\nERROR = %v\n", email,id,err)
  return 1, nil
}


func LoadTemplate (file string, emailContentFile string, email string) (string,error) {
  content, err := ioutil.ReadFile(file) // For read access.
  if err != nil {
  	log.Fatal(err)
    return "", err
  }
  emailContent, err := ioutil.ReadFile(emailContentFile) // For read access.
  if err != nil {
  	log.Fatal(err)
    return "", err
  }
  Name, token := core.GetVillagerNameToken(email)

  //str := strings.ReplaceAll(string(content), "Jay MacIntosh", Name) //Not supported ?
  str := strings.Replace(string(content), "<!-- EMAIL CONTENT -->", string(emailContent), -1)
  str = strings.Replace(str, "###Name###", Name, -1)
  str = strings.Replace(str, "###ConfirmationToken###", token, -1)
  str = strings.Replace(str, "###Domain###", domain, -1)

  return str,err  // convert content to a 'string'
}
