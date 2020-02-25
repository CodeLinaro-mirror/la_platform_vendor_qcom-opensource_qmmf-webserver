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
pushd $TARGET_FOLDER/pkg > /dev/null
export GOPATH=`pwd`
cd ..
export GOROOT=`pwd`
popd > /dev/null
export PATH=$TARGET_FOLDER/bin:$PATH
export GOARCH=arm
export GOOS=android
export CGO_ENABLED=1
export CC=$ANDROID_BUILD_TOP/prebuilts/gcc/linux-x86/arm/arm-linux-androideabi-4.9/bin/arm-linux-androideabi-gcc

export CGO_CFLAGS="\
  -I$ANDROID_BUILD_TOP/prebuilts/ndk/r11/platforms/android-24/arch-arm/usr/include \
"
export CGO_LDFLAGS=" \
  --sysroot=$ANDROID_BUILD_TOP/prebuilts/ndk/r11/platforms/android-24/arch-arm \
"

if [ "$1" == "false" ]; then
 export CGO_LDFLAGS="$CGO_LDFLAGS -lcutils"
 export CGO_CFLAGS="$CGO_CFLAGS -DLOG_LEVEL_KPI"
else
 export CGO_CFLAGS="$CGO_CFLAGS -DDISABLE_CUTILS"
fi
