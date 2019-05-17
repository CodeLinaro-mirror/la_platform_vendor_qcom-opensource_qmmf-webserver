// +build !android

/*
* Copyright (c) 2018, 2019, The Linux Foundation. All rights reserved.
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

package platform

import (
    . "common"
    "github.com/bitly/go-simplejson"
    "log"
    "io/ioutil"
    "net/http"
    "net/url"
    "strconv"
    "strings"
    . "system/smap"
    . "os/exec"
    "bytes"
    "os"
    "time"
)

const (
     __create_multicamera_URL string = "http://127.0.0.1:4000/createmulticamera"

     //Shell command string
     Shell_string string = "/bin/sh"
)

// Proxy base port
var __basePort uint64 = 8080

func __get_resp_vcid(resp *http.Response) int {
    body, err := ioutil.ReadAll(resp.Body)

    if err != nil {
        log.Printf("Server read body err:%v \n", err)
    }
    log.Printf("Server connect resp body:%v \n", string(body))

    js, err := simplejson.NewJson(body)

    sid, _ := js.Get("VirtualCameraId").Int()

    defer resp.Body.Close()

    return sid
}

func Create_multicamera() int {
    v := url.Values{}
    v.Set("camera_ids", "[0,1]")

    log.Printf("Server create multicamera HTTP request:%v \n", v.Encode())
    body := ioutil.NopCloser(strings.NewReader(v.Encode()))

    respSC := Http_post(__create_multicamera_URL, body)
    vcid := __get_resp_vcid(respSC)
    return vcid
}

func Set_rtsp_proxy(state int, sess string, sessinfo Session) string {
    offset := Bmap.Find_first_zero_bit()
    log.Printf("offset is:%v\n", offset)

    Bmap.SetBit(offset, 1)

    port := strconv.FormatUint(__basePort+offset, 10)

    sessinfo.ProxyConf[state].Offset = offset
    sessinfo.ProxyConf[state].ProxyCmd = Command("rtsp_proxy", port)
    sessinfo.ProxyConf[state].Port = port

    err := sessinfo.ProxyConf[state].ProxyCmd.Start()

    if err != nil {
        log.Fatal(err)
    }

    SMap.Set(sess, sessinfo)

    return port
}

func Close_rtsp_proxy(state int, sess string) {
    // Close proxy
    sessinfo, _ := SMap.Get(sess)

    if sessinfo.ProxyConf[state].ProxyCmd != nil {
        sessinfo.ProxyConf[state].ProxyCmd.Process.Kill()

        Bmap.SetBit(sessinfo.ProxyConf[state].Offset, 0)

        w_err := sessinfo.ProxyConf[state].ProxyCmd.Wait()
        log.Printf("Command finished with error: %v", w_err)

        sessinfo.ProxyConf[state].ProxyCmd = nil
        sessinfo.ProxyConf[state].Port = ""
        SMap.Set(sess, sessinfo)
    }
}

func Exec_get_pid_cmd(getcmd string) string {
    cmd := Command(Shell_string, "-c", getcmd)

    var out bytes.Buffer
    cmd.Stdout = &out

    err := cmd.Run()

    if err != nil {
        log.Printf("Error exec getpid cmd: %v", err)
    }

    return strings.Replace(out.String(), "\n", "", -1)
}

func GetCameraIp() string {
    return ""
}

func Monitor_Qmmf_Webserver_Pid(ticker *time.Ticker) {
    pid := Exec_get_pid_cmd("pidof qmmf-webserver")
    log.Printf("qmmf-webserver pid:%v\n", pid)
    for _ = range ticker.C {
        newpid := Exec_get_pid_cmd("pidof qmmf-webserver")
        if pid != newpid {
            log.Printf("qmmf-webserver newpid:%v\n", newpid)
            log.Printf("Restarting ipc-webserver as qmmf-webserver pid has changed\n")
            ticker.Stop()
            os.Exit(0)
            break
        }
    }
}


