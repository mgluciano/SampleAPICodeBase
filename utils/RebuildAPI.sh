echo "Updating villageplaning Repo"
cd ~/thevillage/villageplaning/
git pull
echo "Built Code Base"

# Finished As Remaining code is obsolete with LaunchAPI.sh
#
#cd ~/go/bin/
#echo ""
#go build ../src/github.com/thevillage/villageplaning/app/api.go
#ls -al api*
#echo "Re Launching API"
#PS=`ps x |grep ./api |grep -v grep|cut -d " " -f 2`
#echo "->"$PS"<-";
#kill $PS
#nohup ./api &> nohupApi.out&
#echo "DONE :-) "
#PS=`ps x |grep ./api |grep -v grep|cut -d " " -f 2`
#echo "Now running API->"$PS"<-";
