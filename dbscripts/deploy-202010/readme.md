# Create new Youtube API Key
- Create a new API key for accessing Youtbue APIs using a caring village account.
- Instructions here: https://developers.google.com/youtube/v3/getting-started
- Also shared the pdf file: 'Create YouTube API Key.pdf'
- Once the API key is generated, update it in two places:
1. repo `thevillage` file: `js/script.js`
2. repo `villageplanning` file: `admin/js/config.js`

```
var YT_KEY = "<api-key>";
```

# DB Updates
- Import SQL files in order
    - table-video.sql
    - alter-table-villager.sql
    - create-new-tables.sql
    - table-questions.sql
    - table-question_options.sql
    - table-profiles.sql
    - table-question_profile.sql


# New environment variables (configs) required
- Most likely these need to be added in .bash_profile
```
export SENDPULSE_CLIENT_ID=<sendpulse-access-key>
export SENDPULSE_CLIENT_SECRET=<sendpulse-secret-key>
export SENDPULSE_MAILING_LIST_ID=<sendpulse-mailing-list-id>
```

# Build new executable `run`
```
cd ~/go/bin/
go build ~/go/src/github.com/thevillage/villageplaning/app/run.go
```
**Note:** This is in addition to the existing excutables: `api`, `web`, `admin` and `SendEmails`

# Cronjobs
1. Update the timing for existing cronjob to send emails every 5 minutes

```
*/5 * * * * /home/ec2-user/go/bin/SendEmails >> /home/ec2-user/logs/SendEmail.log 2>&1
```

2. Add new cronjob to sync emails with SendPulse

```
# sync mailing list to sendpulse
0 * * * * /home/ec2-user/go/bin/run -command=sync_mailing_list >> /home/ec2-user/logs/sync_mailing_list.log 2>&1
```

