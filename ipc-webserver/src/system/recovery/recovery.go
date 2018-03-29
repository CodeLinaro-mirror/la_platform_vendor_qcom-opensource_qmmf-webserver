/*
* Copyright (c) 2017-2018 The Linux Foundation. All rights reserved.
*
* Redistribution and use in source and binary forms, with or without
* modification, are permitted provided that the following conditions are
* met:
*     * Redistributions of source code must retain the above copyright
*       notice, this list of conditions and the following disclaimer.
*     * Redistributions in binary form must reproduce the above
*       copyright notice, this list of conditions and the following
*       disclaimer in the documentation and/or other materials provided
*       with the distribution.
*     * Neither the name of The Linux Foundation nor the names of its
*       contributors may be used to endorse or promote products derived
*       from this software without specific prior written permission.
*
* THIS SOFTWARE IS PROVIDED "AS IS" AND ANY EXPRESS OR IMPLIED
* WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF
* MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NON-INFRINGEMENT
* ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS
* BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
* CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
* SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR
* BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY,
* WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE
* OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN
* IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/

package recovery

import (
    "fmt"
    "log"
    "time"
    . "common"
    "os"
)

func getQmmfWebserverPid() int {
    f, err := os.Open(PID_FILENAME)
    if err != nil {
        log.Printf("getQmmfWebserverPid :: error opening PID file: %v", err)
        return 0
    }
    defer f.Close()

    var pid int
    _, err = fmt.Fscanln(f, &pid)
    if err != nil {
        log.Printf("getQmmfWebserverPid :: Failed to read PID %v", err)
        return 0
    }

    return pid
}

func Monitor_qmmf_webserver() {
    pid := getQmmfWebserverPid()

    log.Printf("qmmf-webserver pid:%v\n", pid)

    for {

        time.Sleep(1000 * time.Millisecond)

        newpid := getQmmfWebserverPid()

        if pid != newpid {
            log.Printf("qmmf-webserver newpid:%v\n", newpid)

            Save_file(TMP_CAMERA_IP_FILE, []byte(CameraIp))

            os.Exit(0)
            break
        }
    }
}
