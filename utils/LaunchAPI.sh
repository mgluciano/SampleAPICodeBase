#!/bin/bash
echo `date`
cd ~/thevillage/thevillage/
git pull 
echo  "Updating the Web thevillage Code Base"
echo "Re Launching Web Site"

echo `date`
echo "Updating villageplaning Repo"
cd ~/thevillage/villageplaning/
git pull
echo "Building Code Base"

cd ~/go/bin/
echo "Building"
go build ../src/github.com/thevillage/villageplaning/app/api.go
go build ../src/github.com/thevillage/villageplaning/app/run.go
go build ../src/github.com/thevillage/villageplaning/website/web.go
go build ../src/github.com/thevillage/villageplaning/SES/SendEmails.go
echo "Built"

#ls -al api*
sleep 5 ;

echo "Kill Prior API and WEB API"
ps aux | grep  ./api | awk '{print $2}' | xargs kill -9
ps aux | grep  ./web | awk '{print $2}' | xargs kill -9
#`ps aux | grep -ie ./api | awk '{print "kill -9 " $2}'`
#`ps aux | grep -ie ./web | awk '{print "kill -9 " $2}'`
sleep 5;

echo "Removing Older GZ files" 
rm /home/ec2-user/logs/*.out.gz


echo "Zipping Prior Out Files "
gzip /home/ec2-user/logs/*.out



echo "Re Launching API"
for n in {1..16}
do
   out=$(( $n % 2 ))
   port=$(( 8079 + $n ))
   if [ $out -eq 0 ]
   then
       filename="/home/ec2-user/logs/nohupWeb$n.out"
       echo "$n is ODD number file name= $filename"
       echo "launching web on port $port"
       if [ !  -f "$filename" ]; then
         echo "touching $filename"
         touch $filename
       fi
       nohup ./web $port > $filename 2>&1&
   else

       filename="/home/ec2-user/logs/nohupAPI$n.out"
       echo "$n is even number file name= $filename"
       echo "launching api on port $port"
       if [ !  -f "$filename" ]; then
         echo "touching $filename"
         touch $filename
       fi
       nohup ./api $port > $filename 2>&1&
   fi
done

ps aux |grep ./api
ps aux |grep ./web

echo "FINISHED" + `date`
echo "";
echo "";

exit;
