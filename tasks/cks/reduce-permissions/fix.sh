#!/bin/bash
set -euo pipefail
kubectl delete clusterrolebinding pipelines
kubectl delete rolebinding team -n shop
kubectl create role deployer -n shop --verb=get,list,patch --resource=deployments.apps
kubectl create rolebinding deployer -n shop --role=deployer --serviceaccount=ci:deployer
