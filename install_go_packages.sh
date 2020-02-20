#!/bin/bash

# Copyright (c) 2016, 2018, 2020, The Linux Foundation. All rights reserved.
#
# Redistribution and use in source and binary forms, with or without
# modification, are permitted provided that the following conditions are
# met:
#     * Redistributions of source code must retain the above copyright
#       notice, this list of conditions and the following disclaimer.
#     * Redistributions in binary form must reproduce the above
#       copyright notice, this list of conditions and the following
#       disclaimer in the documentation and/or other materials provided
#       with the distribution.
#     * Neither the name of The Linux Foundation nor the names of its
#       contributors may be used to endorse or promote products derived
#       from this software without specific prior written permission.
#
# THIS SOFTWARE IS PROVIDED "AS IS" AND ANY EXPRESS OR IMPLIED
# WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF
# MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NON-INFRINGEMENT
# ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS
# BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
# CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
# SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR
# BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY,
# WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE
# OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN
# IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

export TARGET_FOLDER=$ANDROID_BUILD_TOP/prebuilts/go/linux-x86
if [ ! -d "$TARGET_FOLDER" ]; then
  echo "Cannot find go prebuilt !!!"
  return -1
fi

STATUS_COMPLETED="Completed"

if test -f "$TARGET_FOLDER/log.txt"; then
  while IFS='' read -r LINE || [[ -n "$LINE" ]]; do
    STATUS=`echo $LINE | rev | cut -f 1 -d ' ' | rev`
  done < "$TARGET_FOLDER/log.txt"
  if [ "$STATUS" == "$STATUS_COMPLETED" ]; then
    return 0
  fi
fi

echo "Install Start" > $TARGET_FOLDER/log.txt

pushd $TARGET_FOLDER/pkg > /dev/null
export GOPATH=`pwd`
cd ..
export GOROOT=`pwd`
export PATH=$TARGET_FOLDER/bin:$PATH
unset GOARCH GOOS CGO_ENABLED

GO_BIN_PATH=`which go`
GO_VERSION=`go version`
echo $GO_BIN_PATH >> $TARGET_FOLDER/log.txt
echo $GO_VERSION >> $TARGET_FOLDER/log.txt

go get github.com/gorilla/mux
if [ ! $? -eq 0 ]; then
  echo "Error: Cannot get gorilla mux" >> $TARGET_FOLDER/log.txt
  popd > /dev/null
  return -3
fi
echo "go gorilla mux received" >> $TARGET_FOLDER/log.txt

go get github.com/gorilla/websocket
if [ ! $? -eq 0 ]; then
  echo "Error: Cannot get gorilla websocket" >> $TARGET_FOLDER/log.txt
  popd > /dev/null
  return -3
fi
echo "go gorilla websocket received" >> $TARGET_FOLDER/log.txt

go get github.com/gorilla/context
if [ ! $? -eq 0 ]; then
  echo "Error: Cannot get gorilla context" >> $TARGET_FOLDER/log.txt
  popd > /dev/null
  return -3
fi
echo "go gorilla context received" >> $TARGET_FOLDER/log.txt

go get github.com/bitly/go-simplejson
if [ ! $? -eq 0 ]; then
  echo "Error: Cannot get bitly go-simplejson" >> $TARGET_FOLDER/log.txt
  popd > /dev/null
  return -3
fi
echo "go bitly go-simplejson received" >> $TARGET_FOLDER/log.txt

echo "Install $STATUS_COMPLETED" >> $TARGET_FOLDER/log.txt
popd > /dev/null
