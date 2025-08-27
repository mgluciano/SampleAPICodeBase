#!/bin/bash
echo "Updating villageplaning Repo"
cd ~/thevillage/villageplaning/
git pull
echo "Building Code Base"

cd ~/go/bin/
echo "Building"
go build ../src/github.com/thevillage/villageplaning/website/admin.go
echo "Built"

#ls -al api*
sleep 5 ;

echo "Kill Prior Admin"
ps aux | grep  ./admin | awk '{print $2}' | xargs kill -9
#`ps aux | grep -ie ./api | awk '{print "kill -9 " $2}'`
#`ps aux | grep -ie ./web | awk '{print "kill -9 " $2}'`
sleep 5;

echo "ReLaunching Admin"
for n in {1..5}
do
   port=$(( 9089 + $n ))
   filename="/home/ec2-user/logs/nohupAdmin$n.out"
   echo "$n is running Admin logging to = $filename"
   echo "launching Admin on port $port"
   if [ !  -f "$filename" ]; then
     echo "touching $filename"
     touch $filename
   fi
   nohup ./admin $port &> $filename&
done
ps aux |grep ./admin


exit;
