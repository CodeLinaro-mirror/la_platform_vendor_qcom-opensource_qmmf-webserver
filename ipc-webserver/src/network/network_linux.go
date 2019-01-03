// +build !android

/*
* Copyright (c) 2018, The Linux Foundation. All rights reserved.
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

package network

/*
#cgo LDFLAGS: -lnetwork_interface
#include "qmmf_network_interface.h"
*/
import "C"
import (
    . "common"
    "unsafe"
    "log"
)

// QMMF handle for Network
var QmmfNetworkHandle interface{} = nil

func DeInitNetwork() {
   closeNetworkHandle()
   return
}

func EnableWifi(mode int) bool {
    if mode == STAMode {
        return enableWifiSTA()
    } else if mode == APMode {
        return enableWifiAP()
    } else if mode == APSTAMode {
        return enableWifiAPSTA()
    }
    return false
}

func DisableWifi(mode int) bool {
    return disableWifiMode()
}

func getNetworkHandle() bool {
    if QmmfNetworkHandle != nil {
        log.Printf("Qmmf Handle for Network Interface already exists")
        return true
    }

    QmmfNetworkHandle = unsafe.Pointer(C.QmmfNetworkInterfaceOpen())
    if QmmfNetworkHandle == nil {
        return false
    }
    return true
}

func closeNetworkHandle() {
    if QmmfNetworkHandle == nil {
        log.Printf("No network handle to close")
        return
    }
    C.QmmfNetworkInterfaceClose(QmmfNetworkHandle.(unsafe.Pointer))
    log.Printf("Successfully closed network handle")
    QmmfNetworkHandle = nil
    return
}

func enableWifiAP() bool {
    if(!getNetworkHandle()) {
        log.Printf("Cannot fetch network handle")
        return false
    }
    if C.EnableWifiAP(QmmfNetworkHandle.(unsafe.Pointer)) != 0 {
        log.Printf("Failed to enable AP mode")
        closeNetworkHandle()
        return false
    }
    log.Printf("Enabled AP mode sucessfully")
    return true
}

func enableWifiSTA() bool {
    if(!getNetworkHandle()) {
        log.Printf("Cannot fetch network handle")
        return false
    }
    if C.EnableWifiSTA(QmmfNetworkHandle.(unsafe.Pointer)) != 0 {
        log.Printf("Failed to enable STA mode")
        closeNetworkHandle()
        return false
    }
    log.Printf("Enabled STA mode sucessfully")
    return true
}

func enableWifiAPSTA() bool {
    if(!getNetworkHandle()) {
        log.Printf("Cannot fetch network handle")
        return false
    }
    if C.EnableWifiAPSTA(QmmfNetworkHandle.(unsafe.Pointer)) != 0 {
        log.Printf("Failed to enable AP+STA mode")
        closeNetworkHandle()
        return false
    }
    log.Printf("Enabled AP+STA mode sucessfully")
    return true
}

func disableWifiMode() bool {
    if(QmmfNetworkHandle == nil) {
        log.Printf("No network handle available")
        return false
    }
    if C.DisableWifi(QmmfNetworkHandle.(unsafe.Pointer)) != 0 {
        log.Printf("Failed to disable the mode")
        return false
    }
    log.Printf("Disabled mode sucessfully")
    return true
}