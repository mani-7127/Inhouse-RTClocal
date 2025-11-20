#!/bin/bash

startSSHTunnel() 
{
    rm -rf /mnt/app/jamun/ngrok.log
    /home/pi/ngrok authtoken "$1"
    /home/pi/ngrok tcp 22 --log=stdout > /mnt/app/jamun/ngrok.log 2>&1 </dev/null &
    chmod 777 /mnt/app/jamun/ngrok.log
}

startHTTPTunnel() 
{
    rm -rf /mnt/app/jamun/ngrok.log
    /home/pi/ngrok authtoken "$1"
    /home/pi/ngrok http --log=stdout -auth="ucam:$2" 8000 > /mnt/app/jamun/ngrok.log 2>&1 </dev/null &
    chmod 777 /mnt/app/jamun/ngrok.log
}

stopTunnel()
{
    kill -15 `pgrep ngrok`
    echo killed
    rm -rf /mnt/app/jamun/ngrok.log
}

while getopts a:t:p: flag
do
    case "${flag}" in
        a) action=${OPTARG};;
        t) token=${OPTARG};;
        p) pwd=${OPTARG};;
    esac
done
echo $token

if [[ $action == "KILL" ]]
then
   stopTunnel
elif [[ $action == "STARTSSH" ]]
then
   startSSHTunnel "$token"
elif  [[ $action == "STARTHTTP" ]]
then
    startHTTPTunnel "$token" "$pwd"
fi