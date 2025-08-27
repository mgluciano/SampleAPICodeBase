
echo "Updating Repo With Branch "$1
cd ~/thevillage/thevillage/
git checkout $1
git pull
echo "Built Code Base FROM "$1
git checkout master

echo "New Site Code Deployed"
