#!/bin/bash
set -euo pipefail
kubectl create serviceaccount deployer -n ci
kubectl create role deployer -n apps --verb=get,list,watch,update,patch --resource=deployments.apps
kubectl create rolebinding deployer -n apps --role=deployer --serviceaccount=ci:deployer
