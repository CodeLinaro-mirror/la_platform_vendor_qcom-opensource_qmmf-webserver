/*
* Copyright (c) 2016-2018, The Linux Foundation. All rights reserved.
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
package main

/*

#cgo CFLAGS: -Ihttpinterface/inc
#cgo LDFLAGS: -ldl

#include <stdio.h>
#include <stdlib.h>
#include <dlfcn.h>
#include <sys/types.h>
#include <stdint.h>
#include <errno.h>
#include <string.h>

#include "qmmf_http_interface.h"

#define LIB_PATH "libhttp_interface.so"
#define MODULE_NAME "QMMF_MODULE"

#ifdef LOG_LEVEL_KPI
#include <cutils/properties.h>
#include <cutils/trace.h>

#define BASE_KPI_FLAG 1
#define DETAIL_KPI_FLAG 2

#define STR_EXPAND(tok) #tok
#define STR(tok) STR_EXPAND(tok)

volatile uint32_t kpi_debug_level;

#define WEB_KPI_GET_MASK() ({\
char prop[PROPERTY_VALUE_MAX];\
property_get("persist.qmmfwebserver.kpi.debug", prop, STR(BASE_KPI_FLAG)); \
kpi_debug_level = atoi (prop);})

#define WEB_KPI_BEGIN_BASE(name) ({\
if (kpi_debug_level >= BASE_KPI_FLAG) { \
    atrace_begin(ATRACE_TAG_ALWAYS, name); \
}\
})

#define WEB_KPI_END_BASE() ({\
if (kpi_debug_level >= BASE_KPI_FLAG) { \
    atrace_end(ATRACE_TAG_ALWAYS); \
}\
})

#define WEB_KPI_BEGIN_DETAIL(name) ({\
if (kpi_debug_level >= DETAIL_KPI_FLAG) { \
    atrace_begin(ATRACE_TAG_ALWAYS, name); \
}\
})

#define WEB_KPI_END_DETAIL() ({\
if (kpi_debug_level >= DETAIL_KPI_FLAG) { \
    atrace_end(ATRACE_TAG_ALWAYS); \
}\
})

#else
#define WEB_KPI_GET_MASK()     do {} while (0)
#define WEB_KPI_BEGIN_BASE(name) do {} while (0)
#define WEB_KPI_END_BASE()     do {} while (0)
#define WEB_KPI_BEGIN_DETAIL(name) do {} while (0)
#define WEB_KPI_END_DETAIL()     do {} while (0)
#endif

void kpi_get_mask() {
    WEB_KPI_GET_MASK();
}

void base_kpi_begin(const char* str) {
    WEB_KPI_BEGIN_BASE(str);
}

void base_kpi_end() {
    WEB_KPI_END_BASE();
}

typedef struct qmmf_handle_t {
    void *lib_handle;
    struct qmmf_module_t qmmf_mod;
    struct qmmf_http_interface_t *qmmf_intf;
} qmmf_handle;

qmmf_handle *qmmf_open() {
    qmmf_handle *ret = NULL;
    void *handle;
    struct qmmf_http_interface_t *qmmf_intf;
    int32_t status;

    handle = dlopen(LIB_PATH, RTLD_NOW);
    if (NULL == handle) {
        printf("%s: Unable to open web interface library: %s!\n",
            __func__, dlerror());
        errno = -1;
        goto EXIT;
    }

    qmmf_intf = (struct qmmf_http_interface_t *) dlsym(handle, MODULE_NAME);
    if (NULL == qmmf_intf) {
        printf("%s: Cannot find web interface: %s!\n",
            __func__, dlerror());
        errno = -1;
        goto EXIT;
    }

    ret = (qmmf_handle *) malloc(sizeof(qmmf_handle));
    if (NULL == ret) {
        printf("%s: No resources for QMMF handle!", __func__);
        errno = -ENOMEM;
        goto EXIT;
    }

    status = qmmf_intf->open(&ret->qmmf_mod);
    if (0 != status) {
        printf("%s: Module open failed: %d", __func__, status);
        errno = status;
        goto EXIT;
    }

    ret->qmmf_intf = qmmf_intf;
    ret->lib_handle = handle;

    return ret;

EXIT:

    if (handle) {
        dlclose(handle);
    }

    if (ret) {
        free(ret);
    }

    return NULL;
}

int32_t qmmf_close(qmmf_handle *handle) {
    int32_t ret;
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    if (NULL == handle->qmmf_intf) {
        printf("%s: Invalid interface!\n", __func__);
        return -EINVAL;
    }

    ret = handle->qmmf_intf->close(&handle->qmmf_mod);
    dlclose(handle->lib_handle);
    free(handle);

    return ret;
}

int32_t qmmf_connect(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.connect(&handle->qmmf_mod);
}

int32_t qmmf_disconnect(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.disconnect(&handle->qmmf_mod);
}

int32_t qmmf_start_camera(qmmf_handle *handle, uint32_t camera_id,
                          struct qmmf_camera_start_param_t start_parm) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.start_camera(&handle->qmmf_mod, camera_id,
                                         start_parm);
}

int32_t qmmf_stop_camera(qmmf_handle *handle, uint32_t camera_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.stop_camera(&handle->qmmf_mod, camera_id);
}

int32_t qmmf_create_session(qmmf_handle *handle, uint32_t *session_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.create_session(&handle->qmmf_mod, session_id);
}

int32_t qmmf_delete_session(qmmf_handle *handle, uint32_t session_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.delete_session(&handle->qmmf_mod, session_id);
}

int32_t qmmf_create_video_track(qmmf_handle *handle,
                                struct qmmf_video_track_param_t params) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.create_video_track(&handle->qmmf_mod, params);
}

int32_t qmmf_delete_video_track(qmmf_handle *handle, uint32_t session_id,
                                uint32_t track_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.delete_video_track(&handle->qmmf_mod, session_id,
                                               track_id);
}

int32_t qmmf_create_audio_track(qmmf_handle *handle,
        struct qmmf_audio_track_param_t params) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.create_audio_track(&handle->qmmf_mod, params);
}

int32_t qmmf_delete_audio_track(qmmf_handle *handle, uint32_t session_id,
                                uint32_t track_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.delete_audio_track(&handle->qmmf_mod, session_id,
                                               track_id);
}

int32_t qmmf_stop_session(qmmf_handle *handle, uint32_t session_id,
                          uint32_t flush) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.stop_session(&handle->qmmf_mod, session_id, flush);
}

int32_t qmmf_start_session(qmmf_handle *handle, uint32_t session_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.start_session(&handle->qmmf_mod, session_id);
}

struct qmmf_image_result_t qmmf_capture_image(qmmf_handle *handle,
                           struct qmmf_image_param_t image_param) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        struct qmmf_image_result_t ret;
        memset(&ret, 0, sizeof(ret));
        return ret;
    }

    return handle->qmmf_mod.capture_image(&handle->qmmf_mod, image_param);
}

struct qmmf_status_t *qmmf_get_status(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return NULL;
    }

    return handle->qmmf_mod.get_status(&handle->qmmf_mod);
}

int32_t qmmf_vam_config(qmmf_handle *handle,
                        const char *json_config) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.vam_config(&handle->qmmf_mod, json_config);
}

int32_t qmmf_vam_remove_config(qmmf_handle *handle,
                               const char *json_config) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.vam_remove_config(&handle->qmmf_mod, json_config);
}

int32_t qmmf_vam_enroll(qmmf_handle *handle,
                        struct qmmf_vam_enrollment_info_t enroll_info) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.vam_enroll_data(&handle->qmmf_mod, enroll_info);
}

int32_t qmmf_vam_disenroll(qmmf_handle *handle,
                           uint32_t event_type,
                           const char *id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.vam_disenroll_data(&handle->qmmf_mod, event_type, id);
}

int32_t qmmf_set_camera_params(qmmf_handle *handle,
                               struct qmmf_camera_parameters_t params) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.set_camera_params(&handle->qmmf_mod, params);
}

int32_t qmmf_create_overlay(qmmf_handle *handle, uint32_t track_id,
                             uint32_t *overlay_id,
                             struct qmmf_overlay_param_t *params) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.create_overlay(&handle->qmmf_mod, track_id,
                                           overlay_id, params);
}

int32_t qmmf_delete_overlay(qmmf_handle *handle, uint32_t track_id,
                            uint32_t overlay_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.delete_overlay(&handle->qmmf_mod, track_id,
                                           overlay_id);
}

int32_t qmmf_set_overlay(qmmf_handle *handle, uint32_t track_id,
                         uint32_t overlay_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.set_overlay(&handle->qmmf_mod, track_id,
                                        overlay_id);
}

int32_t qmmf_remove_overlay(qmmf_handle *handle, uint32_t track_id,
                            uint32_t overlay_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.remove_overlay(&handle->qmmf_mod, track_id,
                                           overlay_id);
}

int32_t qmmf_get_overlay(qmmf_handle *handle, uint32_t track_id,
                         uint32_t overlay_id,
                         struct qmmf_overlay_param_t *params) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.get_overlay(&handle->qmmf_mod, track_id,
                                        overlay_id, params);
}

int32_t qmmf_update_overlay(qmmf_handle *handle, uint32_t track_id,
                            uint32_t overlay_id,
                            struct qmmf_overlay_param_t *params) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.update_overlay(&handle->qmmf_mod, track_id,
                                           overlay_id, params);
}

int32_t qmmf_create_multicamera(qmmf_handle *handle, uint32_t *camera_ids,
                                uint32_t num_camera,
                                uint32_t *virtual_camera_id) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.create_multicamera(&handle->qmmf_mod, camera_ids,
                                               num_camera, virtual_camera_id);
}

int32_t qmmf_configure_multicamera(qmmf_handle *handle,
                                   struct qmmf_multi_camera_param_t *params) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.configure_multicamera(&handle->qmmf_mod, params);
}

struct qmmf_db_result_t qmmf_database_command(qmmf_handle *handle,
                                              struct qmmf_db_param_t *params,
                                              uint32_t *event_type,
                                              uint32_t *index_range) {
    params->event_type = event_type;
    params->index_range = index_range;
    return handle->qmmf_mod.database_command(&handle->qmmf_mod,
                                             params);
}

int32_t qmmf_audio_player_connect(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.audio_player_connect(&handle->qmmf_mod);
}

int32_t qmmf_audio_player_prepare(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.audio_player_prepare(&handle->qmmf_mod);
}

int32_t qmmf_audio_player_start(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.audio_player_start(&handle->qmmf_mod);
}

int32_t qmmf_audio_player_stop(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.audio_player_stop(&handle->qmmf_mod);
}

int32_t qmmf_audio_player_delete(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.audio_player_delete(&handle->qmmf_mod);
}

int32_t qmmf_audio_player_disconnect(qmmf_handle *handle) {
    if (NULL == handle) {
        printf("%s: Invalid handle!\n", __func__);
        return -EINVAL;
    }

    return handle->qmmf_mod.audio_player_disconnect(&handle->qmmf_mod);
}
*/
import "C"
import "log"
import "fmt"
import "unsafe"
import "strconv"
import "net/http"
import "encoding/json"
import "encoding/base64"
import "github.com/gorilla/mux"
import "github.com/gorilla/context"
import "runtime/debug"
import "os"
import "bytes"
import "encoding/binary"
import "io/ioutil"
import "strings"
import "time"
import "os/exec"

type HttpHeaderContent struct {
    ContentType string
    ContentValue string
}

var HTTPHeader = HttpHeaderContent {"Content-Type", "application/json"}

var StatusUnsupported = "Not supported yet"
var StatusSuccess = "Success"
var StatusUnknown = "Unknown"

var ErrorTrue = "true"
var ErrorNone = "none"

type Result struct {
    Status string
    Error string
}

type SnapshotResult struct {
    Timestamp C.int64_t
    Data string
    Status string
    Error string
}

type DatabaseResult struct {
    Command C.uint32_t
    Data string
    DataSize C.uint32_t
    ElementsCount C.uint32_t
    Status C.uint32_t
}

type SessionId struct {
    SessionId C.uint32_t
}

type VirtualCameraId struct {
    VirtualCameraId C.uint32_t
}

type InputParameters struct {
    SessionId string
    CameraId string
    ZSLWidth string
    ZSLHeight string
    ZSLMode string
    ZSLQueueDepth string
    Flags string
    Framerate string
    Bitrate string
    LowPowerMode string
    TrackId string
    TrackWidth string
    TrackHeight string
    TrackCodec string
    TrackOutput string
    ImageWidth string
    ImageHeight string
    ImageQuality string
    Flush string
    SampleRate string
    NumChannels string
    BitDepth string
    VAMConfig string
    VAMEnrollObjectType string
    VAMEnrollEventType string
    VAMEnrollFormat string
    VAMEnrollWidth string
    VAMEnrollHeight string
    VAMEnrollId string
    VAMEnrollName string
    VAMEnrollImageId string
    VAMEnrollData string
    VAMDisenrollEventType string
    VAMDisenrollId string
    NRMode string
    HDRMode string
    IRMode string
    EISMode string
    Zoom string
    OverlayId string
    OverlayType string
    OverlayPosition string
    OverlayColor string
    OverlayUserText string
    OverlayWidth string
    OverlayHeight string
    OverlayStartX string
    OverlayStartY string
    OverlayImageLocation string
    OverlayBoxName string
    OverlayDate string
    Overlaytime string
    OverlayImageType string
    OverlayImageBuffer string
    OverlayImageSize string
    OverlayImageBufferUpdated string
    CameraIds string
    VideoId string
    ImageId string
    DBSession string
    DBCommand string
    DBId string
    DBEventType string
    DBMaxEventCnt string
    DBFrameTs string
    DBFrameTs1 string
    DBPageIndex string
    DBIndexRange string
    LinkTrackID string
}

var input_params = InputParameters {
    "session_id",
    "camera_id",
    "zsl_width",
    "zsl_height",
    "zsl_mode",
    "zsl_queue_depth",
    "flags",
    "framerate",
    "bitrate",
    "low_power_mode",
    "track_id",
    "track_width",
    "track_height",
    "track_codec",
    "track_output",
    "image_width",
    "image_height",
    "image_quality",
    "flush",
    "sample_rate",
    "num_channels",
    "bit_depth",
    "vam_config",
    "vam_enroll_object_type",
    "vam_enroll_event_type",
    "vam_enroll_format",
    "vam_enroll_width",
    "vam_enroll_height",
    "vam_enroll_id",
    "vam_enroll_name",
    "vam_enroll_image_id",
    "vam_enroll_data",
    "vam_disenroll_event_type",
    "vam_disenroll_id",
    "nr_mode",
    "hdr_mode",
    "ir_mode",
    "eis_mode",
    "zoom",
    "ov_id",
    "ov_type",
    "ov_position",
    "ov_color",
    "ov_user_text",
    "ov_width",
    "ov_height",
    "ov_start_x",
    "ov_start_y",
    "ov_image_location",
    "ov_box_name",
    "ov_date",
    "ov_time",
    "ov_image_type",
    "ov_image_buffer",
    "ov_image_size",
    "ov_image_buffer_updated",
    "camera_ids",
    "video_id",
    "image_id",
    "db_session",
    "db_command",
    "db_id",
    "db_event_type",
    "db_max_event_cnt",
    "db_frame_ts",
    "db_frame_ts1",
    "db_page_index",
    "db_index_range",
    "link_track_id",
}

// Start of KEY and LED related const and var.

type timeval struct {
    Sec  int32
    Usec int32
}

type InputEvent struct {
    Time  timeval         // time in seconds since epoch at which event occurred
    Type  uint16          // event type - one of ecodes.EV_*
    Code  uint16          // event code related to the event type
    Value int32           // event value related to the event type
}

// QMMF clients
const (
    SELF = iota           // Keys
    REMOTE_CLIENT         // ipc-webserver
)

// QMMF states
const (
    DEVICE_IDLE = iota
    CONNECTION             // Connect successful
    CAMERA_ON              // Start successful
    SESSION_EXIST          // Create Session successful
    TRACK_EXIST            // Create video track successful
    SESSION_RUNNING        // Start session successful
)

// Key codes
const (
    POWER_KEY    = 116
    WIFI_KEY     = 528
    RECORD_KEY   = 766
    SNAPSHOT_KEY = 767
)

// Key event and led nodes
const (
    CAMERA_INPUT_EVENT string = "/dev/input/event2"   // For record and snapshot key
    SYSTEM_INPUT_EVENT string = "/dev/input/event0"   // for power and wifi key
    LED_DIR            string = "/sys/class/leds/"
    BATTERY_LED_RED    string = "red/brightness"
    BATTERY_LED_GREEN  string = "green/brightness"
    BATTERY_STATUS     string = "/sys/class/power_supply/battery/status"
    BATTERY_CAPACITY   string = "/sys/class/power_supply/battery/capacity"
)

// LED states
const (
    LED_ON  string = "255"
    LED_OFF string = "0"
)

const __camera_id  = 2

// flags
var QMMF_STATE = DEVICE_IDLE
var QMMF_CLIENT = SELF

var __track_params = C.struct_qmmf_video_track_param_t {
    camera_id: __camera_id, width:4096,
    height: 2048, framerate: 30,
    codec:C.CODEC_AVC,
    bitrate:10000000,
    output:C.TRACK_OUTPUT_MP4,
    low_power_mode: 0,
    track_id: 1, session_id: 0}

var __capture_params = C.struct_qmmf_image_param_t{
    width: 4096,
    height: 2048,
    quality: 90,
    camera_id: __camera_id}

var __audio_params = C.struct_qmmf_audio_track_param_t {
    sample_rate: 48000,
    num_channels: 1,
    bit_depth: 16,
    bitrate: 128000,
    codec:C.CODEC_AAC,
    output:C.AUDIO_TRACK_OUTPUT_MP4,
    track_id: 0, session_id: 0}

var __battery_status string
var __battery_level int
var __battery_led_color string

// End of KEY and LED related const and var

var qmmf_handle = C.qmmf_open()

func base_kpi_begin(name string) *C.char {
    var funcName = C.CString(name)
    C.base_kpi_begin(funcName)
    return funcName
}

func base_kpi_end (funcName *C.char) {
    C.base_kpi_end()
    C.free(unsafe.Pointer(funcName))
}

func PostConnectHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostConnectHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.int32_t(-1)
    if (QMMF_STATE == DEVICE_IDLE) {
        err = C.qmmf_connect(qmmf_handle)
    }
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
        QMMF_CLIENT = REMOTE_CLIENT
    } else {
        var status = fmt.Sprintf("Connect failed: %d", err)
        res = Result{status, ErrorTrue}
    }
    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostDisconnectHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostDisconnectHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.qmmf_disconnect(qmmf_handle)
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Disconnect failed: %d", err)
        res = Result{status, ErrorTrue}
    }
    j, _ := json.Marshal(res)

    w.Write(j)

    // Reset QMMF_STATE and QMMF_CLIENT
    QMMF_STATE = DEVICE_IDLE
    QMMF_CLIENT = SELF
    debug.FreeOSMemory()  // Forcing GC and release unused heap to system
    base_kpi_end(cFunctionName)
}

func PostCreatesessionHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostCreatetSessionHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var session_id = C.uint32_t(0)
    var err = C.qmmf_create_session(qmmf_handle, &session_id)
    if (0 == err) {
        var session_result = SessionId{session_id}
        j, _ := json.Marshal(session_result)
        w.Write(j)
    } else {
        var status = fmt.Sprintf("Session create failed: %d", err)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
    }
    base_kpi_end(cFunctionName)
}

func PostDeletesessionHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostDeletesessionHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var session_id = C.uint32_t(0)
    session_id, err, res = queryUintParam(r, input_params.SessionId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_delete_session(qmmf_handle, session_id)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Session delete failed: %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func queryUintParam(r *http.Request, param string) (ret C.uint32_t,
    err int, res Result) {
    var value = r.PostFormValue(param)
    err = 0
    if 0 < len(value) {
        var uintValue, status = strconv.ParseUint(value, 10, 32)
        if nil != status {
            res = Result {"Error converting string to integer", ErrorTrue}
            err = -1
        } else {
            ret = C.uint32_t(uintValue)
        }
    } else {
        res = Result {"Parameter missing", ErrorTrue}
        err = -1
    }

    return
}

func queryUint64Param(r *http.Request, param string) (ret C.uint64_t,
    err int, res Result) {
    var value = r.PostFormValue(param)
    err = 0
    if 0 < len(value) {
        var uintValue, status = strconv.ParseUint(value, 10, 64)
        if nil != status {
            res = Result {"Error converting string to integer64", ErrorTrue}
            err = -1
        } else {
            ret = C.uint64_t(uintValue)
        }
    } else {
        res = Result {"Parameter missing", ErrorTrue}
        err = -1
    }

    return
}

func queryFloatParam(r *http.Request, param string) (ret C.float,
    err int, res Result) {
    var value = r.PostFormValue(param)
    err = 0
    if 0 < len(value) {
        var floatValue, status = strconv.ParseFloat(value, 32)
        if nil != status {
            res = Result {"Error converting string to float", ErrorTrue}
            err = -1
        } else {
            ret = C.float(floatValue)
        }
    } else {
        res = Result {"Parameter missing", ErrorTrue}
        err = -1
    }

    return
}

func PostStartcameraHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostStartcameraHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var params = C.struct_qmmf_camera_start_param_t {0, 0, 0, 0, 0, 0}
    var camera_id = C.uint32_t(0)

    camera_id, err, res = queryUintParam(r, input_params.CameraId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.zsl_width, err, res = queryUintParam(r, input_params.ZSLWidth)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.zsl_height, err, res = queryUintParam(r, input_params.ZSLHeight)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.frame_rate, err, res = queryUintParam(r, input_params.Framerate)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.flags, err, res = queryUintParam(r, input_params.Flags)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.zsl_queue_depth, err, res = queryUintParam(r, input_params.ZSLQueueDepth)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.zsl_mode, err, res = queryUintParam(r, input_params.ZSLMode)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var stat = C.int32_t(-1)
    if (QMMF_CLIENT == REMOTE_CLIENT) {
        stat = C.qmmf_start_camera(qmmf_handle, camera_id, params)
    }
    if (0 == stat) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("camera start failed: %d", stat)
        res = Result{status, ErrorTrue}
    }
    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostStopcameraHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostStopcameraHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var camera_id = C.uint32_t(0)

    camera_id, err, res = queryUintParam(r, input_params.CameraId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var stat = C.qmmf_stop_camera(qmmf_handle, camera_id)
    if (0 == stat) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("camera stop failed: %d", stat)
        res = Result{status, ErrorTrue}
    }
    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostCaptureImageHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostCaptureImageHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var params = C.struct_qmmf_image_param_t{0, 0, 0, 0}

    params.camera_id, err, res = queryUintParam(r, input_params.CameraId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.width, err, res = queryUintParam(r, input_params.ImageWidth)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.height, err, res = queryUintParam(r, input_params.ImageHeight)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.quality, err, res = queryUintParam(r, input_params.ImageQuality)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var stat = C.qmmf_capture_image(qmmf_handle, params)
    if nil != stat.snapshot_buffer {
        var buffer = (*[1<<30]byte)(unsafe.Pointer(stat.snapshot_buffer))[0:stat.snapshot_size]
        var snapshot = SnapshotResult {Timestamp: stat.timestamp,
                                       Data: base64.StdEncoding.EncodeToString(buffer),
                                       Status:StatusSuccess, Error: ErrorNone}
        j,_ := json.Marshal(snapshot)
        w.Write(j)
    } else {
        var status = fmt.Sprintf("image capture failed: %d", stat)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
    }

    if nil != stat.snapshot_buffer {
        C.free(unsafe.Pointer(stat.snapshot_buffer))
    }
    base_kpi_end(cFunctionName)
}

func PostCreateAudiotrackHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostCreateAudiotrackHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var params = C.struct_qmmf_audio_track_param_t {sample_rate: 0,
                                                    num_channels: 0,
                                                    bit_depth: 0,
                                                    bitrate: 0,
                                                    codec:C.CODEC_MAX_AUDIO,
                                                    output:C.AUDIO_TRACK_OUTPUT_MAX,
                                                    track_id: 0, session_id: 0}

    params.codec, err, res = queryUintParam(r, input_params.TrackCodec)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }
    if C.CODEC_MAX_AUDIO <= params.codec {
        var status = fmt.Sprintf("Invalid codec value: %d max: %d",
                                 params.codec, C.CODEC_MAX_AUDIO-1)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    } else if (C.CODEC_PCM != params.codec) {
        params.bitrate, err, res = queryUintParam(r, input_params.Bitrate)
        if 0 != err {
            j, _ := json.Marshal(res)
            w.Write(j)
            base_kpi_end(cFunctionName)
            return
        }
    }

    params.output, err, res = queryUintParam(r, input_params.TrackOutput)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }
    if C.AUDIO_TRACK_OUTPUT_MAX <= params.output {
        var status = fmt.Sprintf("Invalid output value: %d max: %d",
                                 params.output, C.AUDIO_TRACK_OUTPUT_MAX-1)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.session_id, err, res = queryUintParam(r, input_params.SessionId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.sample_rate, err, res = queryUintParam(r, input_params.SampleRate)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.num_channels, err, res = queryUintParam(r, input_params.NumChannels)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.bit_depth, err, res = queryUintParam(r, input_params.BitDepth)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var stat = C.qmmf_create_audio_track(qmmf_handle, params)
    if (0 == stat) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("audio track create failed: %d", stat)
        res = Result{status, ErrorTrue}
    }
    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostDeleteAudiotrackHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostDeleteAudiotrackHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var session_id = C.uint32_t(0)
    session_id, err, res = queryUintParam(r, input_params.SessionId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_delete_audio_track(qmmf_handle, session_id, track_id)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("audio track delete failed: %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostCreateVideotrackHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostCreateVideotrackHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var params = C.struct_qmmf_video_track_param_t {camera_id: 0, width:0,
                                                    height: 0, framerate: 0,
                                                    codec:C.CODEC_MAX,
                                                    output:C.TRACK_OUTPUT_RTSP,
                                                    low_power_mode: 0,
                                                    track_id: 0, session_id: 0,
                                                    link_track_id: 0}

    params.camera_id, err, res = queryUintParam(r, input_params.CameraId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.width, err, res = queryUintParam(r, input_params.TrackWidth)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.height, err, res = queryUintParam(r, input_params.TrackHeight)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.codec, err, res = queryUintParam(r, input_params.TrackCodec)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }
    if C.CODEC_MAX <= params.codec {
        var status = fmt.Sprintf("Invalid codec value: %d max: %d",
                                 params.codec, C.CODEC_MAX-1)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    } else if (C.CODEC_HEVC == params.codec) || (C.CODEC_AVC == params.codec) {
        params.bitrate, err, res = queryUintParam(r, input_params.Bitrate)
        if 0 != err {
            j, _ := json.Marshal(res)
            w.Write(j)
            base_kpi_end(cFunctionName)
            return
        }
    }

    params.output, err, res = queryUintParam(r, input_params.TrackOutput)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }
    if C.TRACK_OUTPUT_MAX <= params.output {
        var status = fmt.Sprintf("Invalid output value: %d max: %d",
                                 params.output, C.TRACK_OUTPUT_MAX)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.session_id, err, res = queryUintParam(r, input_params.SessionId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.framerate, err, res = queryFloatParam(r, input_params.Framerate)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.low_power_mode, err, res = queryUintParam(r, input_params.LowPowerMode)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    // link_track_id is optional
    var value = r.PostFormValue(input_params.LinkTrackID)
    if 0 < len(value) {
        var uintValue, status = strconv.ParseUint(value, 10, 32)
        if nil != status {
            res = Result {"Error converting string to integer", ErrorTrue}
            err = -1
        } else {
            params.link_track_id = C.uint32_t(uintValue)
        }
    } else {
        params.link_track_id = 0;
    }

    var stat = C.qmmf_create_video_track(qmmf_handle, params)
    if (0 == stat) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("video track create failed: %d", stat)
        res = Result{status, ErrorTrue}
    }
    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostDeleteVideotrackHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostDeleteVideotrackHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var session_id = C.uint32_t(0)
    session_id, err, res = queryUintParam(r, input_params.SessionId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_delete_video_track(qmmf_handle, session_id, track_id)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("video track delete failed: %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostStartsessionHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostStartsessionHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var session_id = C.uint32_t(0)
    session_id, err, res = queryUintParam(r, input_params.SessionId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_start_session(qmmf_handle, session_id)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("session start failed: %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostStopsessionHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostStopsessionHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var session_id = C.uint32_t(0)
    session_id, err, res = queryUintParam(r, input_params.SessionId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var flush = C.uint32_t(0)
    flush, err, res = queryUintParam(r, input_params.Flush)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_stop_session(qmmf_handle, session_id, flush)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("session stop failed: %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostVamConfigHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostVamConfigHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var value = r.PostFormValue(input_params.VAMConfig)
    if 0 >= len(value) {
        res = Result {"JSON config parameter missing", ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var json_config = C.CString(value)
    var rc = C.qmmf_vam_config(qmmf_handle, json_config)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("VAM configuration failed: %d", rc)
        res = Result{status, ErrorTrue}
    }
    C.free(unsafe.Pointer(json_config))

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostVamRemoveConfigHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostVamRemoveConfigHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var value = r.PostFormValue(input_params.VAMConfig)
    if 0 >= len(value) {
        res = Result {"JSON config parameter missing", ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var json_config = C.CString(value)
    var rc = C.qmmf_vam_remove_config(qmmf_handle, json_config)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("VAM remove configuration failed: %d", rc)
        res = Result{status, ErrorTrue}
    }
    C.free(unsafe.Pointer(json_config))

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostVamEnrollHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostVamEnrollHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var params = C.struct_qmmf_vam_enrollment_info_t{nil, nil, nil, nil, 0,
                                                     0, 0, 0, 0}

    params.object_type, err, res = queryUintParam(r, input_params.VAMEnrollObjectType)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.event_type, err, res = queryUintParam(r, input_params.VAMEnrollEventType)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.image_format, err, res = queryUintParam(r, input_params.VAMEnrollFormat)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.image_width, err, res = queryUintParam(r, input_params.VAMEnrollWidth)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.image_height, err, res = queryUintParam(r, input_params.VAMEnrollHeight)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    data, stat := base64.StdEncoding.DecodeString(r.PostFormValue(input_params.VAMEnrollData))
    if nil != stat {
        log.Println("status:", stat)
        res = Result {"Failed to decode base64 data", ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }
    if 0 == len(data) {
        res = Result {"Empty enrollment data!", ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.data = (*C.uint8_t)(unsafe.Pointer(&data[0]))

    params.id = C.CString(r.PostFormValue(input_params.VAMEnrollId))
    params.display_name = C.CString(r.PostFormValue(input_params.VAMEnrollName))
    params.img_id = C.CString(r.PostFormValue(input_params.VAMEnrollImageId))

    var rc = C.qmmf_vam_enroll(qmmf_handle, params)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("VAM enrollment failed: %d", rc)
        res = Result{status, ErrorTrue}
    }
    C.free(unsafe.Pointer(params.id))
    C.free(unsafe.Pointer(params.display_name))
    C.free(unsafe.Pointer(params.img_id))

    j, _ := json.Marshal(res)
    w.Write(j)
}

func PostVamDisenrollHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostVamDisenrollHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var event_type = C.uint32_t(0)
    var id = C.CString(r.PostFormValue(input_params.VAMDisenrollId))
    var err = 0

    event_type, err, res = queryUintParam(r, input_params.VAMDisenrollEventType)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        return
    }

    var rc = C.qmmf_vam_disenroll(qmmf_handle, event_type, id)
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("VAM disenrollment failed: %d", rc)
        res = Result{status, ErrorTrue}
    }
    C.free(unsafe.Pointer(id))

    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func queryStringParameter (r *http.Request, query string) (res *C.char,
                                                           present C.uint8_t) {
    present = 0
    res = nil
    var value = r.PostFormValue(query)
    if 0 < len(value) {
        res = C.CString(value)
        present = 1;
    }

    return
}

func PostSetCameraParamHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostSetCameraParamHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var params = C.struct_qmmf_camera_parameters_t{camera_id:0,
                                                   nr_mode: nil,
                                                   nr_mode_set: 0,
                                                   hdr_mode: nil,
                                                   hdr_mode_set: 0,
                                                   ir_mode: nil,
                                                   ir_mode_set: 0,
                                                   eis_mode: nil,
                                                   eis_mode_set: 0,
                                                   zoom: 0.0}

    params.camera_id, err, res = queryUintParam(r, input_params.CameraId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params.nr_mode, params.nr_mode_set = queryStringParameter(r, input_params.NRMode)
    params.hdr_mode, params.hdr_mode_set = queryStringParameter(r, input_params.HDRMode)
    params.ir_mode, params.ir_mode_set = queryStringParameter(r, input_params.IRMode)
    params.eis_mode, params.eis_mode_set = queryStringParameter(r, input_params.EISMode)
    params.zoom, err, res = queryFloatParam(r, input_params.Zoom)

    var rc = C.qmmf_set_camera_params(qmmf_handle, params);
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Camera configuration failed: %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)

    if nil != params.nr_mode {
        C.free(unsafe.Pointer(params.nr_mode))
    }
    if nil != params.hdr_mode {
        C.free(unsafe.Pointer(params.hdr_mode))
    }
    if nil != params.ir_mode {
        C.free(unsafe.Pointer(params.ir_mode))
    }
    if nil != params.eis_mode {
        C.free(unsafe.Pointer(params.eis_mode))
    }
    base_kpi_end(cFunctionName)
}

func ParseOverlayParams(r *http.Request) (ret C.struct_qmmf_overlay_param_t,
                                          err int, res Result) {
    res = Result{StatusSuccess, ErrorNone}
    err = 0

    var v = r.PostFormValue(input_params.OverlayType)
    if 0 < len(v) {
        ret.ov_type, err = GetOverlayTypeString(v)
        if 0 != err {
            res = Result {"Error parsing overlay type", ErrorTrue}
            return ret, err, res
        }
    } else {
        err = -1
        res =  Result {"Overlay type is missing!", ErrorTrue}
        return ret, err, res
    }

    switch  ret.ov_type {
    case C.DATE_TIME:
        v = r.PostFormValue(input_params.OverlayPosition)
        if 0 < len(v) {
            ret.position, err = GetOverlayPositionString(v)
            if 0 != err {
                res = Result {"Error parsing overlay position", ErrorTrue}
                return ret, err, res
            }
        } else {
            err = -1
            res =  Result {"Overlay position is missing!", ErrorTrue}
            return ret, err, res
        }

        ret.color, err, res = queryUintParam(r, input_params.OverlayColor)
        if 0 != err {
            return ret, err, res
        }

        v = r.PostFormValue(input_params.OverlayDate)
        if 0 < len(v) {
            ret.date, err = GetOverlayDateString(v)
            if 0 != err {
                res = Result {"Error parsing overlay date", ErrorTrue}
                return ret, err, res
            }
        } else {
            err = -1
            res =  Result {"Overlay date parameter is missing!", ErrorTrue}
            return ret, err, res
        }

        v = r.PostFormValue(input_params.Overlaytime)
        if 0 < len(v) {
            ret.time, err = GetOverlayTimeString(v)
            if 0 != err {
                res = Result {"Error parsing overlay time", ErrorTrue}
                return ret, err, res
            }
        } else {
            err = -1
            res =  Result {"Overlay time parameter is missing!", ErrorTrue}
            return ret, err, res
        }

        ret.start_x, err, res = queryUintParam(r, input_params.OverlayStartX)
        if 0 != err {
            return ret, err, res
        }

        ret.start_y, err, res = queryUintParam(r, input_params.OverlayStartY)
        if 0 != err {
            return ret, err, res
        }

        ret.width, err, res = queryUintParam(r, input_params.OverlayWidth)
        if 0 != err {
            return ret, err, res
        }

        ret.height, err, res = queryUintParam(r, input_params.OverlayHeight)
        if 0 != err {
            return ret, err, res
        }
    case C.USERTEXT:
        v = r.PostFormValue(input_params.OverlayPosition)
        if 0 < len(v) {
            ret.position, err = GetOverlayPositionString(v)
            if 0 != err {
                res = Result {"Error parsing overlay position", ErrorTrue}
                return ret, err, res
            }
        } else {
            err = -1
            res =  Result {"Overlay position is missing!", ErrorTrue}
            return ret, err, res
        }

        ret.color, err, res = queryUintParam(r, input_params.OverlayColor)
        if 0 != err {
            return ret, err, res
        }

        ret.start_x, err, res = queryUintParam(r, input_params.OverlayStartX)
        if 0 != err {
            return ret, err, res
        }

        ret.start_y, err, res = queryUintParam(r, input_params.OverlayStartY)
        if 0 != err {
            return ret, err, res
        }

        ret.width, err, res = queryUintParam(r, input_params.OverlayWidth)
        if 0 != err {
            return ret, err, res
        }

        ret.height, err, res = queryUintParam(r, input_params.OverlayHeight)
        if 0 != err {
            return ret, err, res
        }

        v = r.PostFormValue(input_params.OverlayUserText)
        if 0 < len(v) {
            ret.user_text = C.CString(v)
        } else {
            err = -1
            res =  Result {"Overlay user text is missing!", ErrorTrue}
            return ret, err, res
        }
    case C.STATICIMAGE:
        v = r.PostFormValue(input_params.OverlayPosition)
        if 0 < len(v) {
            ret.position, err = GetOverlayPositionString(v)
            if 0 != err {
                res = Result {"Error parsing overlay position", ErrorTrue}
                return ret, err, res
            }
        } else {
            err = -1
            res =  Result {"Overlay position is missing!", ErrorTrue}
            return ret, err, res
        }

        v = r.PostFormValue(input_params.OverlayImageLocation)
        if 0 < len(v) {
            ret.image_location = C.CString(v)
        } else {
            err = -1
            res =  Result {"Overlay image location is missing!", ErrorTrue}
            return ret, err, res
        }

        v = r.PostFormValue(input_params.OverlayImageType)
        if 0 < len(v) {
            ret.image_type, err = GetOverlayStaticImageTypeString(v)
            if 0 != err {
                res = Result {"Error parsing overlay image type", ErrorTrue}
                return ret, err, res
            }
        } else {
            err = -1
            res =  Result {"Overlay Image Type is missing!", ErrorTrue}
            return ret, err, res
        }

        ret.start_x, err, res = queryUintParam(r, input_params.OverlayStartX)
        if 0 != err {
            return ret, err, res
        }

        ret.start_y, err, res = queryUintParam(r, input_params.OverlayStartY)
        if 0 != err {
            return ret, err, res
        }

        ret.width, err, res = queryUintParam(r, input_params.OverlayWidth)
        if 0 != err {
            return ret, err, res
        }

        ret.height, err, res = queryUintParam(r, input_params.OverlayHeight)
        if 0 != err {
            return ret, err, res
        }

    case C.BOUNDINGBOX:
        ret.color, err, res = queryUintParam(r, input_params.OverlayColor)
        if 0 != err {
            return ret, err, res
        }

        v = r.PostFormValue(input_params.OverlayBoxName)
        if 0 < len(v) {
            ret.box_name = C.CString(v)
        } else {
            err = -1
            res =  Result {"Overlay bounding box name is missing!", ErrorTrue}
            return ret, err, res
        }

        ret.start_x, err, res = queryUintParam(r, input_params.OverlayStartX)
        if 0 != err {
            return ret, err, res
        }

        ret.start_y, err, res = queryUintParam(r, input_params.OverlayStartY)
        if 0 != err {
            return ret, err, res
        }

        ret.width, err, res = queryUintParam(r, input_params.OverlayWidth)
        if 0 != err {
            return ret, err, res
        }

        ret.height, err, res = queryUintParam(r, input_params.OverlayHeight)
        if 0 != err {
            return ret, err, res
        }
    case C.PRIVACYMASK:
        ret.color, err, res = queryUintParam(r, input_params.OverlayColor)
        if 0 != err {
            return ret, err, res
        }

        ret.start_x, err, res = queryUintParam(r, input_params.OverlayStartX)
        if 0 != err {
            return ret, err, res
        }

        ret.start_y, err, res = queryUintParam(r, input_params.OverlayStartY)
        if 0 != err {
            return ret, err, res
        }

        ret.width, err, res = queryUintParam(r, input_params.OverlayWidth)
        if 0 != err {
            return ret, err, res
        }

        ret.height, err, res = queryUintParam(r, input_params.OverlayHeight)
        if 0 != err {
            return ret, err, res
        }
    default:
        err = -1
        res = Result {"Unsupported overlay type!", ErrorTrue}
        return ret, err, res
    }

    return ret, err, res
}

func PostCreateMultiCameraHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var list_of_ids = r.PostFormValue(input_params.CameraIds)
    log.Println("list of camera ids: ", list_of_ids)
    var cam_ids []C.uint32_t
    err := json.Unmarshal([]byte(list_of_ids), &cam_ids)
    if err != nil {
        var status = fmt.Sprintf("Invalid format, use format:[0,1]", err)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        return
    }
    var virtual_camera_id = C.uint32_t(0)
    var num_camera = (C.uint32_t)(len(cam_ids))
    var ret = C.qmmf_create_multicamera(qmmf_handle, &cam_ids[0], num_camera,
                                        &virtual_camera_id)
    if (0 == ret) {
        var result = VirtualCameraId{virtual_camera_id}
        j, _ := json.Marshal(result)
        w.Write(j)
    } else {
        var status = fmt.Sprintf("create multi camera failed: %d", ret)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
    }
}

func PostConfigureMultiCameraHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    //TODO:
}

func GetStringOverlayTime(ovtime C.enum_qmmf_overlay_time_t) string {
    switch ovtime {
    case C.HHMMSS_24HR:
        return "hhmmss_24hr"
    case C.HHMMSS_AMPM:
        return "hhmmss_ampm"
    case C.HHMM_24HR:
        return "hhmm_24hr"
    case C.HHMM_AMPM:
        return "hhmm_ampm"
    }

    return "invalid"
}

func GetOverlayDateString(ovdate string) (ret C.enum_qmmf_overlay_date_t,
    err int) {
    err = 0
    switch ovdate {
    case "yyyymmdd":
        return C.YYYYMMDD, err
    case "mmddyyyy":
        return C.MMDDYYYY, err
    default:
        err = -1
    }

    return C.YYYYMMDD, err
}

func GetStringOverlayDate(ovdate C.enum_qmmf_overlay_date_t) string {
    switch ovdate {
    case C.YYYYMMDD:
        return "yyyymmdd"
    case C.MMDDYYYY:
        return "mmddyyyy"
    }

    return "invalid"
}

func GetOverlayTimeString(ovtime string) (ret C.enum_qmmf_overlay_time_t,
                                          err int) {
    err = 0
    switch ovtime {
    case "hhmmss_24hr":
        return C.HHMMSS_24HR, err
    case "hhmmss_ampm":
        return C.HHMMSS_AMPM, err
    case "hhmm_24hr":
        return C.HHMM_24HR, err
    case "hhmm_ampm":
        return C.HHMM_AMPM, err
    default:
        err = -1
    }

    return C.HHMMSS_24HR, err
}

func GetStringOverlayPosition(ovpos C.enum_qmmf_overlay_position_t) string {
    switch ovpos {
    case C.TOPLEFT:
        return "topleft"
    case C.TOPRIGHT:
        return "topright"
    case C.CENTER:
        return "center"
    case C.BOTTOMLEFT:
        return "bottomleft"
    case C.BOTTOMRIGHT:
        return "bottomright"
    case C.RANDOM:
        return "random"
    case C.NONE:
        return "none"
    }

    return "invalid"
}

func GetOverlayPositionString(ovposition string) (ret C.enum_qmmf_overlay_position_t,
                                                  err int) {
    err = 0
    switch ovposition {
    case "topleft":
        return C.TOPLEFT, err
    case "topright":
        return C.TOPRIGHT, err
    case "center":
        return C.CENTER, err
    case "bottomleft":
        return C.BOTTOMLEFT, err
    case "bottomright":
        return C.BOTTOMRIGHT, err
    case "random":
        return C.RANDOM, err
    case "none":
        return C.NONE, err
    default:
        err = -1
    }

    return C.NONE, err
}

func GetStringOverlayType(ovtype C.enum_qmmf_overlay_type_t) string {
    switch ovtype {
    case C.DATE_TIME:
        return "datetime"
    case C.USERTEXT:
        return "usertext"
    case C.STATICIMAGE:
        return "staticimage"
    case C.BOUNDINGBOX:
        return "boundingbox"
    case C.PRIVACYMASK:
        return "privacymask"
    }

    return "invalid"
}

func GetOverlayTypeString(ovtype string) (ret C.enum_qmmf_overlay_type_t,
                                          err int) {
    err = 0
    switch ovtype {
    case "datetime":
        return C.DATE_TIME, err
    case "usertext":
        return C.USERTEXT, err
    case "staticimage":
        return C.STATICIMAGE, err
    case "boundingbox":
        return C.BOUNDINGBOX, err
    case "privacymask":
        return C.PRIVACYMASK, err
    default:
        err = -1
    }

    return C.DATE_TIME, err
}

func GetStringOverlayStaticImageType(ovimage C.enum_qmmf_overlay_image_type_t) string {
    switch ovimage {
    case C.FILEPATH:
        return "filetype"
    case C.BLOBTYPE:
        return "blobtype"
    }

    return "invalid"
}

func GetOverlayStaticImageTypeString(ovimage string) (ret C.enum_qmmf_overlay_image_type_t,
    err int) {
    err = 0
    switch ovimage {
    case "filetype":
        return C.FILEPATH, err
    case "blobtype":
        return C.BLOBTYPE, err
    default:
        err = -1
    }

    return C.FILEPATH, err
}

func releaseOverlayParams(params *C.struct_qmmf_overlay_param_t) {
    if nil != params.box_name {
        C.free(unsafe.Pointer(params.box_name))
    }

    if nil != params.user_text {
        C.free(unsafe.Pointer(params.user_text))
    }

    if nil != params.image_location {
        C.free(unsafe.Pointer(params.image_location))
    }
}

func PostCreateOverlayHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostCreateOverlayHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err int = 0
    var overlayId = C.uint32_t(0)
    var params = C.struct_qmmf_overlay_param_t {ov_type: C.DATE_TIME,
                                                position: C.NONE,
                                                color:0,
                                                time: C.HHMMSS_24HR,
                                                date: C.YYYYMMDD,
                                                start_x:0,
                                                start_y:0,
                                                width:0,
                                                height:0,
                                                box_name:nil,
                                                user_text:nil,
                                                image_type: C.FILEPATH,
                                                image_location:nil,
                                                image_buffer:nil,
                                                image_size:0,
                                                image_buffer_updated:0}

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params, err, res = ParseOverlayParams(r)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_create_overlay(qmmf_handle, track_id, &overlayId, &params);
    if (0 != rc) {
        var status = fmt.Sprintf("Error during overlay create : %d", rc)
        res = Result{status, ErrorTrue}
    } else {
        var status = fmt.Sprintf("%d", overlayId)
        res = Result{status, ErrorNone}
    }

    releaseOverlayParams(&params)
    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostDeleteOverlayHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostDeleteOverlayHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err int = 0
    var overlayId = C.uint32_t(0)

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    overlayId, err, res = queryUintParam(r, input_params.OverlayId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_delete_overlay(qmmf_handle, track_id, overlayId);
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Error during overlay delete : %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostSetOverlayHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostSetOverlayHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err int = 0

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var overlayId = C.uint32_t(0)
    overlayId, err, res = queryUintParam(r, input_params.OverlayId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_set_overlay(qmmf_handle, track_id, overlayId);
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Error during overlay set : %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostRemoveOverlayHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostRemoveOverlayHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err int = 0

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var overlayId = C.uint32_t(0)
    overlayId, err, res = queryUintParam(r, input_params.OverlayId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_remove_overlay(qmmf_handle, track_id, overlayId);
    if (0 == rc) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Error during overlay remove : %d", rc)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostGetOverlayHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostGetOverlayHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err int = 0
    var params = C.struct_qmmf_overlay_param_t {ov_type: C.DATE_TIME,
                                                position: C.NONE,
                                                color:0,
                                                time: C.HHMMSS_24HR,
                                                date: C.YYYYMMDD,
                                                start_x:0,
                                                start_y:0,
                                                width:0,
                                                height:0,
                                                box_name:nil,
                                                user_text:nil,
                                                image_type: C.FILEPATH,
                                                image_location:nil,
                                                image_buffer:nil,
                                                image_size:0,
                                                image_buffer_updated:0}

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var overlayId = C.uint32_t(0)
    overlayId, err, res = queryUintParam(r, input_params.OverlayId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_get_overlay(qmmf_handle, track_id, overlayId, &params);
    if (0 != rc) {
        var status = fmt.Sprintf("Error during overlay get : %d", rc)
        res = Result{status, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
    } else {
        var ov_params = map[string]interface{} {
            input_params.OverlayType   : GetStringOverlayType(params.ov_type),
        }

        switch params.ov_type {
        case C.DATE_TIME:
            ov_params[input_params.OverlayStartX] = params.start_x
            ov_params[input_params.OverlayStartY] = params.start_y
            ov_params[input_params.OverlayWidth] = params.width
            ov_params[input_params.OverlayHeight] = params.height
            ov_params[input_params.OverlayDate] = GetStringOverlayDate(params.date)
            ov_params[input_params.Overlaytime] = GetStringOverlayTime(params.time)
            ov_params[input_params.OverlayColor] = params.color
            ov_params[input_params.OverlayPosition] =
                GetStringOverlayPosition(params.position)
        case C.USERTEXT:
            ov_params[input_params.OverlayStartX] = params.start_x
            ov_params[input_params.OverlayStartY] = params.start_y
            ov_params[input_params.OverlayWidth] = params.width
            ov_params[input_params.OverlayHeight] = params.height
            ov_params[input_params.OverlayUserText] = C.GoString(params.user_text)
            ov_params[input_params.OverlayColor] = params.color
            ov_params[input_params.OverlayPosition] =
                GetStringOverlayPosition(params.position)
        case C.STATICIMAGE:
            ov_params[input_params.OverlayStartX] = params.start_x
            ov_params[input_params.OverlayStartY] = params.start_y
            ov_params[input_params.OverlayWidth] = params.width
            ov_params[input_params.OverlayHeight] = params.height
            ov_params[input_params.OverlayImageLocation] =
                C.GoString(params.image_location)
            ov_params[input_params.OverlayPosition] =
                GetStringOverlayPosition(params.position)
            ov_params[input_params.OverlayImageType] =
                GetStringOverlayStaticImageType(params.image_type)
            ov_params[input_params.OverlayImageBuffer] =
                C.GoString(params.image_buffer)
            ov_params[input_params.OverlayImageSize] = params.image_size
            ov_params[input_params.OverlayImageBufferUpdated] =
                params.image_buffer_updated
        case C.BOUNDINGBOX:
            ov_params[input_params.OverlayStartX] = params.start_x
            ov_params[input_params.OverlayStartY] = params.start_y
            ov_params[input_params.OverlayWidth] = params.width
            ov_params[input_params.OverlayHeight] = params.height
            ov_params[input_params.OverlayBoxName] = C.GoString(params.box_name)
            ov_params[input_params.OverlayColor] = params.color
        case C.PRIVACYMASK:
            ov_params[input_params.OverlayColor] = params.color
            ov_params[input_params.OverlayStartX] = params.start_x
            ov_params[input_params.OverlayStartY] = params.start_y
            ov_params[input_params.OverlayWidth] = params.width
            ov_params[input_params.OverlayHeight] = params.height
        }

        j, _ := json.Marshal(ov_params)
        w.Write(j)
    }

    releaseOverlayParams(&params)
    base_kpi_end(cFunctionName)
}

func PostUpdateOverlayHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("PostUpdateOverlayHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err int = 0
    var params = C.struct_qmmf_overlay_param_t {ov_type: C.DATE_TIME,
                                                position: C.NONE,
                                                color:0,
                                                time: C.HHMMSS_24HR,
                                                date: C.YYYYMMDD,
                                                start_x:0,
                                                start_y:0,
                                                width:0,
                                                height:0,
                                                box_name:nil,
                                                user_text:nil,
                                                image_type: C.FILEPATH,
                                                image_location:nil,
                                                image_buffer:nil,
                                                image_size:0,
                                                image_buffer_updated:0}

    var track_id = C.uint32_t(0)
    track_id, err, res = queryUintParam(r, input_params.TrackId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var overlayId = C.uint32_t(0)
    overlayId, err, res = queryUintParam(r, input_params.OverlayId)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    params, err, res = ParseOverlayParams(r)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    var rc = C.qmmf_update_overlay(qmmf_handle, track_id, overlayId, &params);
    if (0 != rc) {
        var status = fmt.Sprintf("Error during overlay update : %d", rc)
        res = Result{status, ErrorTrue}
    } else {
        var status = fmt.Sprintf("%d", overlayId)
        res = Result{status, ErrorNone}
    }

    releaseOverlayParams(&params)
    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

func PostDBCommandHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = 0
    var params = C.struct_qmmf_db_param_t{session: nil,
                                          command: 0,
                                          id: nil,
                                          pts: 0,
                                          pts1: 0,
                                          event_type: nil,
                                          num_event_type: 0,
                                          index_range: nil,
                                          num_index_ranges: 0,
                                          page_index: 0,
                                          max_count: 0}

    params.command, err, res = queryUintParam(r, input_params.DBCommand)
    if 0 != err {
        j, _ := json.Marshal(res)
        w.Write(j)
        return
    }

    var list_of_events = r.PostFormValue(input_params.DBEventType)
    var event_types []C.uint32_t
    var p_event_types *C.uint32_t = (*C.uint32_t)(nil)
    err1 := json.Unmarshal([]byte(list_of_events), &event_types)
    if err1 == nil {
        params.num_event_type = (C.uint32_t)(len(event_types))
        p_event_types = (*C.uint32_t)(&event_types[0])
    }

    params.pts, err, res = queryUint64Param(r, input_params.DBFrameTs)
    params.pts1, err, res = queryUint64Param(r, input_params.DBFrameTs1)
    params.page_index, err, res = queryUintParam(r, input_params.DBPageIndex)
    params.max_count, err, res = queryUintParam(r, input_params.DBMaxEventCnt)

    var list_of_ranges = r.PostFormValue(input_params.DBIndexRange)
    var event_ranges []C.uint32_t
    var p_event_ranges *C.uint32_t = (*C.uint32_t)(nil)
    err2 := json.Unmarshal([]byte(list_of_ranges), &event_ranges)
    if err2 == nil {
        params.num_index_ranges = (C.uint32_t)(len(event_ranges))
        p_event_ranges = (*C.uint32_t)(&event_ranges[0])
    }

    params.id = C.CString(r.PostFormValue(input_params.DBId))
    params.session = C.CString(r.PostFormValue(input_params.DBSession))

    var db_res = C.qmmf_database_command(qmmf_handle, &params, p_event_types, p_event_ranges)
    if (0 == db_res.status) {
        var db_result = DatabaseResult {Command: db_res.command,
                                        Data: "",
                                        DataSize: db_res.data_size,
                                        ElementsCount: db_res.elements_count,
                                        Status: db_res.status}
        if (db_res.data_size > 0) {
            var buffer = (*[1<<30]byte)(unsafe.Pointer(db_res.data))[0:db_res.data_size]
            db_result.Data = base64.StdEncoding.EncodeToString(buffer)
        }
        j,_ := json.Marshal(db_result)
        w.Write(j)
    } else {
        var db_result = DatabaseResult {Command: db_res.command,
                                        Data: "",
                                        DataSize: 0,
                                        ElementsCount: 0,
                                        Status: db_res.status}
        j, _ := json.Marshal(db_result)
        w.Write(j)
    }
    C.free(unsafe.Pointer(params.id))
    C.free(unsafe.Pointer(params.session))

    if nil != db_res.data {
        C.free(unsafe.Pointer(db_res.data))
    }
}

func GetUnsupportedHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("GetUnsupportedHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnsupported, ErrorTrue}
    j, _ := json.Marshal(res)
    w.Write(j)
    base_kpi_end(cFunctionName)
}

type ServerStatus struct{
    Tracks []map[string]interface{}
    AudioTracks []map[string]interface{}
    Cameras []map[string]interface{}
}

func (s C.struct_qmmf_status_t) MarshalJSON() ([]byte, error) {
    var tracks []map[string]interface{} = nil
    var track_count = int(s.num_tracks)
    if 0 < track_count {
        var track_slice = (*[1 << 10]C.struct_qmmf_video_track_status_t) (unsafe.Pointer(s.tracks))[:track_count:track_count]
        for i := 0; i < track_count; i++ {
            var st = map[string]interface{} {
                "camera_id"      : track_slice[i].camera_id,
                "track_id"       : track_slice[i].track_id,
                "session_id"     : track_slice[i].session_id,
                "rtsp_url"       : C.GoString(track_slice[i].rtsp_url),
                "width"          : track_slice[i].width,
                "height"         : track_slice[i].height,
                "framerate"      : track_slice[i].framerate,
                "bitrate"        : track_slice[i].bitrate,
                "codec"          : track_slice[i].codec,
                "output"         : track_slice[i].output,
                "low_power_mode" : track_slice[i].low_power_mode,
            }
            tracks = append(tracks, st)
        }
    }

    var audio_tracks []map[string]interface{} = nil
    track_count = int(s.num_audio_tracks)
    if 0 < track_count {
        var track_slice = (*[1 << 10]C.struct_qmmf_audio_track_param_t) (unsafe.Pointer(s.audio_tracks))[:track_count:track_count]
        for i := 0; i < track_count; i++ {
            var st = map[string]interface{} {
                "sample_rate"    : track_slice[i].sample_rate,
                "track_id"       : track_slice[i].track_id,
                "session_id"     : track_slice[i].session_id,
                "num_channels"   : track_slice[i].num_channels,
                "bit_depth"      : track_slice[i].bit_depth,
                "bitrate"        : track_slice[i].bitrate,
                "codec"          : track_slice[i].codec,
                "output"         : track_slice[i].output,
            }
            audio_tracks = append(audio_tracks, st)
        }
    }

    var cameras []map[string]interface{} = nil
    var camera_count = int(s.num_cameras)
    if 0 < camera_count {
        var camera_slice = (*[1 << 10]C.struct_qmmf_camera_status_t) (unsafe.Pointer(s.cameras))[:camera_count:camera_count]
        for i := 0; i < camera_count; i++ {
            var c = map[string]interface{} {
                "camera_id"     : camera_slice[i].camera_id,
                "zsl_mode"      : camera_slice[i].param.zsl_mode,
                "zsl_q_depth"   : camera_slice[i].param.zsl_queue_depth,
                "zsl_width"     : camera_slice[i].param.zsl_width,
                "zsl_height"    : camera_slice[i].param.zsl_height,
                "framerate"     : camera_slice[i].param.frame_rate,
                "flags"         : camera_slice[i].param.flags,
                "nr_modes"      : C.GoString(camera_slice[i].supported_nr_modes),
                "hdr_modes"     : C.GoString(camera_slice[i].supported_hdr_modes),
                "ir_modes"      : C.GoString(camera_slice[i].supported_ir_modes),
                "eis_modes"      : C.GoString(camera_slice[i].supported_eis_modes),
            }
            cameras = append(cameras, c)
        }
    }

    var status = ServerStatus {
        tracks,
        audio_tracks,
        cameras,
    }

    return json.Marshal(status)
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
    var cFunctionName = base_kpi_begin("RootHandler")
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var status = C.qmmf_get_status(qmmf_handle)
    if nil == status {
        var err = fmt.Sprintf("Error during status query!")
        var res = Result{err, ErrorTrue}
        j, _ := json.Marshal(res)
        w.Write(j)
        base_kpi_end(cFunctionName)
        return
    }

    j, _ := json.Marshal(status)
    w.Write(j)

    if 0 < status.num_tracks {
        C.free(unsafe.Pointer(status.tracks))
    }
    if 0 < status.num_cameras {
        C.free(unsafe.Pointer(status.cameras))
    }
    if 0 < status.num_audio_tracks {
        C.free(unsafe.Pointer(status.audio_tracks))
    }
    C.free(unsafe.Pointer(status))
    base_kpi_end(cFunctionName)
}

func PostAudioPlayerConnect(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.qmmf_audio_player_connect(qmmf_handle)
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Audio Player Connect failed: %d", err)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
}

func PostAudioPlayerPrepare(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.qmmf_audio_player_prepare(qmmf_handle)
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Audio Player Preapare failed: %d", err)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
}

func PostAudioPlayerStart(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.qmmf_audio_player_start(qmmf_handle)
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Audio Player Start failed: %d", err)
        res = Result{status, ErrorTrue}
    }
    j, _ := json.Marshal(res)

    w.Write(j)
}

func PostAudioPlayerStop(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.qmmf_audio_player_stop(qmmf_handle)
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Audio Player Stop failed: %d", err)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
}

func PostAudioPlayerDelete(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.qmmf_audio_player_delete(qmmf_handle)
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Audio Player Delete failed: %d", err)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
}

func PostAudioPlayerDisconnect(w http.ResponseWriter, r *http.Request) {
    w.Header().Set(HTTPHeader.ContentType, HTTPHeader.ContentValue)
    var res = Result{StatusUnknown, ErrorTrue}
    var err = C.qmmf_audio_player_disconnect(qmmf_handle)
    if (0 == err) {
        res = Result{StatusSuccess, ErrorNone}
    } else {
        var status = fmt.Sprintf("Audio Player Disconnect failed: %d", err)
        res = Result{status, ErrorTrue}
    }

    j, _ := json.Marshal(res)

    w.Write(j)
}

func __openFile() (f []*os.File, err error) {
    var temp *os.File
    if __battery_led_color == "Yellow" {
        temp, err = os.OpenFile(LED_DIR+BATTERY_LED_GREEN, os.O_RDWR, 0644)
        if (err != nil) {
            log.Printf("error opening file: %v", err)
            return
        }
        f = append(f, temp)

        temp, err = os.OpenFile(LED_DIR+BATTERY_LED_RED, os.O_RDWR, 0644)
        if (err != nil) {
            log.Printf("error opening file: %v", err)
            return
        }
        f = append(f, temp)
    } else if __battery_led_color == "Green" {
        temp, err = os.OpenFile(LED_DIR+BATTERY_LED_GREEN, os.O_RDWR, 0644)
        if (err != nil) {
            log.Printf("error opening file: %v", err)
            return
        }

        f = append(f, temp)
    } else if __battery_led_color == "Red" {
        temp, err = os.OpenFile(LED_DIR+BATTERY_LED_RED, os.O_RDWR, 0644)
        if (err != nil) {
            log.Printf("error opening file: %v", err)
            return
        }
        f = append(f, temp)
    }

    return f, err
}

func __updateLED(f []*os.File, val string) (err error) {
    for i := 0; i < len(f); i++ {
        _ ,err = f[i].WriteString(val)
        if err != nil {
            log.Println(err)
            break
        }
    }
    return err
}

func __closeFile(f []*os.File) (err error) {
    for i :=0; i < len(f); i++ {
        err = f[i].Close()
        if (err != nil) {
            log.Printf("error closing file: %v", err)
            break
        }
    }
    return err
}

func ledBlinkOnce(f []*os.File) (err error){
    err = __updateLED(f, LED_ON)
    if err != nil {
        return err
    }

    time.Sleep(500 * time.Millisecond)

    err = __updateLED(f, LED_OFF)
    if err != nil {
        return err
    }

    time.Sleep(500 * time.Millisecond)
    if (__battery_status == "Charging") {
        err = __updateLED(f, LED_ON)
        if err != nil {
            return err
        }
        time.Sleep(500 * time.Millisecond)
    }
    return err
}

func ledBlink (f []*os.File) (err error){
    log.Printf("ledBlink|caps:%d length:%d", cap(f), len(f))

    for QMMF_STATE == SESSION_RUNNING {
        err = ledBlinkOnce(f)
        if (err != nil ) {
            log.Println("ledBlinkOnce failed:", err)
            return err
        }
    }
    return err
}

func cameraLEDHandler(isSnapshot bool) {
    if __battery_led_color == "" {
        return
    }

    f, err := __openFile()
    if err != nil {
        return
    }

    log.Printf("ledBlink|color:%s caps:%d length:%d",
               __battery_led_color, cap(f), len(f))
    if isSnapshot{
        err = ledBlinkOnce(f)
        if (err != nil ) {
            log.Println("ledBlinkOnce failed:", err)
            return
        }
    } else {
        err = ledBlink(f)
        if (err != nil ) {
            log.Println("ledBlink failed:", err)
            return
        }
    }
    err = __closeFile(f)
    if err != nil {
        return
    }
}

func checkBatteryLevel() (err error) {
    dat, err := ioutil.ReadFile(BATTERY_STATUS)
    if err != nil {
        log.Printf("error opening file: %v", err)
        return err
    }
    __battery_status := string(dat)

    dat, err = ioutil.ReadFile(BATTERY_CAPACITY)
    if err != nil {
        log.Printf("error opening file: %v", err)
        return err
    }
    dat_str := string(dat[:len(dat)-1])
    __battery_level, err = strconv.Atoi(dat_str)
    if (err != nil) {
        return err
    }

    if __battery_status == "Charging" {
       if ((__battery_level > 15) && (__battery_level < 90)) {
           __battery_led_color = "Yellow"
       }
    }
    if __battery_level < 15 {
        __battery_led_color = "Red"
    } else {
        __battery_led_color = "Green"
    }
    return err
}

func batteryLEDHandler() {
    // This function is responsible for battery status, level, and led color
    // When the charger/USB is connected it also updates led
    err := checkBatteryLevel()
    if (err != nil) {
        return
    }

    var f []*os.File
    f, err = __openFile()
    if err != nil {
        return
    }

    err = ledBlinkOnce(f)
    if (err != nil ) {
        log.Println("ledBlinkOnce failed:", err)
        return
    }
    err = __closeFile(f)
    if err != nil {
        return
    }

    for {
        err = checkBatteryLevel()
        if (err != nil) {
            return
        }
        time.Sleep(5 * time.Second)
    }
}

func cameraInit() C.int32_t {
    var err = C.int32_t(-1)
    if (QMMF_STATE == DEVICE_IDLE) {
        err = C.qmmf_connect(qmmf_handle)
        if (0 != err) {
            log.Println ("Failed to connect !!")
        } else {
            log.Println ("Connected !!")
            QMMF_STATE = CONNECTION
            var params = C.struct_qmmf_camera_start_param_t {0, 8,
                                                             3840, 1920,
                                                             30, 0}
            err = C.qmmf_start_camera(qmmf_handle, __camera_id, params)
            if (0 != err) {
               log.Println ("Failed to Start Camera !!")
            } else {
               log.Println ("Start Camera successful!!")
               QMMF_STATE = CAMERA_ON
            }
        }
    } else {
        log.Println ("Already connected, nothing to Init")
    }
    return err
}

func cameraDeInit() C.int32_t {
    var err = C.int32_t(-1)
    if (QMMF_STATE == CAMERA_ON) {
        err = C.qmmf_stop_camera(qmmf_handle, __camera_id)
        if (0 != err) {
            log.Println ("Failed to Stop Camera !!")
        } else {
            log.Println ("Stop camera sucessful!!")
            QMMF_STATE = CONNECTION
            err = C.qmmf_disconnect(qmmf_handle)
            if (0 != err) {
               log.Println ("Failed to Disconnect !!")
            } else {
               log.Println ("Disconnect successful!!")
               QMMF_STATE = DEVICE_IDLE
            }
        }
    } else {
        log.Println ("Not connected, nothing to DeInit")
    }
    return err
}

func createAndStart(params *C.struct_qmmf_video_track_param_t,
                    audio_params *C.struct_qmmf_audio_track_param_t) C.int32_t {
    var err = C.int32_t(0)
    err = cameraInit()
    if (err == 0) {
        log.Println("CameraInit successful!!")
        err = C.qmmf_create_session(qmmf_handle, &params.session_id)
        if (0 == err) {
            log.Println("Create session successful!!")
            QMMF_STATE = SESSION_EXIST
            err = C.qmmf_create_video_track(qmmf_handle, *params)
            if (0 == err) {
                log.Println("Create video track successful!!")
                QMMF_STATE = TRACK_EXIST
                if (audio_params.track_id != 0) {
                    audio_params.session_id = params.session_id
                    err = C.qmmf_create_audio_track(qmmf_handle, *audio_params)
                    if (0 == err) {
                        log.Println("Create audio track successful!!")
                        err =  C.qmmf_start_session(qmmf_handle, params.session_id)
                    } else {
                        log.Println("Create audio track failed!!")
                        // reset track_id to avoid calling delete_audio_track
                        // in stopAndDestroy
                        audio_params.track_id = 0;
                    }
                } else {
                    err =  C.qmmf_start_session(qmmf_handle, params.session_id)
                }

                if (0 == err) {
                    log.Println("Start Session successful!!")
                    QMMF_STATE = SESSION_RUNNING
                } else {
                    log.Println("Start Session failed!!")
                }
            } else {
                log.Println("Create video track failed!!")
            }
        } else {
            log.Println("Create session failed!!")
        }
    } else {
        log.Println("CameraInit failed!!")
    }
    if (err != 0) {
        err = stopAndCleanUp(*params, *audio_params)
    }
    return err
}

func stopAndCleanUp(params C.struct_qmmf_video_track_param_t,
                    audio_params C.struct_qmmf_audio_track_param_t) C.int32_t {
    var err = C.int32_t(-1)
    switch QMMF_STATE {
        case SESSION_RUNNING:
            err =  C.qmmf_stop_session(qmmf_handle, params.session_id, 0)
            if (0 == err) {
                log.Println("Stop session successful!!")
            } else {
                log.Println("Stop session failed!!")
            }
            QMMF_STATE = TRACK_EXIST
            fallthrough
        case TRACK_EXIST:
            err = C.qmmf_delete_video_track(qmmf_handle, params.session_id,
                                            params.track_id)
            if (0 == err) {
                log.Println("Delete video track successful!!")
                if (audio_params.track_id != 0) {
                    err = C.qmmf_delete_audio_track(qmmf_handle,
                                                    audio_params.session_id,
                                                    audio_params.track_id)
                    if (0 == err) {
                        log.Println("Delete audio track successful!!")
                    } else {
                        log.Println("Delete audio track failed!!")
                    }
                    __audio_params.track_id = 0;
                }
            } else {
                log.Println("Delete video track failed!!")
            }
            QMMF_STATE = SESSION_EXIST
            fallthrough
        case SESSION_EXIST:
            err = C.qmmf_delete_session(qmmf_handle, params.session_id)
            if (0 == err) {
                log.Println("Delete session successful!!")
            } else {
                log.Println("Delete session failed!!")
            }
            QMMF_STATE = CAMERA_ON
            fallthrough
        case CAMERA_ON:
            err = cameraDeInit()
            if (0 == err) {
                log.Println("CameraDeInit successful!!")
            } else {
                log.Println("CameraDeInit failed!!")
            }
            fallthrough
        default:
            QMMF_STATE = DEVICE_IDLE
    }
    return err
}

func recordKeyHandler() {
    var err = C.int32_t(0)
    // Check qmmf status
    // DEVICE_IDLE: createAndStart
    // SESSION_RUNNING: stop and cleanup
    if (QMMF_CLIENT != SELF) {
        return
    }

    if (QMMF_STATE == DEVICE_IDLE) {
        __audio_params.track_id = 101;
        err = createAndStart(&__track_params, &__audio_params)
        if (0 == err) {
            log.Println("createAndStart for record successful!!")
            go cameraLEDHandler(false)
        } else {
            log.Println("createAndStart for record failed!!")
        }
    } else {
        err = stopAndCleanUp(__track_params, __audio_params)
        if (0 == err) {
            log.Println("stopAndCleanUp for record successful!!")
        } else {
            log.Println("stopAndCleanUp for record failed!!")
        }
    }
}

func snapshotKeyHandler() {
    var err = C.int32_t(0)
    if (QMMF_CLIENT != SELF) {
        return
    }

    if (QMMF_STATE == DEVICE_IDLE) {
        track_params := C.struct_qmmf_video_track_param_t {
        camera_id: __camera_id, width:960,
        height: 480, framerate: 30,
        codec:C.CODEC_AVC,
        bitrate:700000,
        output:C.TRACK_OUTPUT_RTSP,
        low_power_mode: 1,
        track_id: 1, session_id: 0}
        err = createAndStart(&track_params, &__audio_params)
        if (0 == err) {
            log.Println("createAndStart for snapshot successful!!")
        } else {
            log.Println("createAndStart for snapshot failed!!")
            return
        }
        var stat = C.qmmf_capture_image(qmmf_handle, __capture_params)
        if nil != stat.snapshot_buffer {
            log.Println("Capture image successful!!")
            go cameraLEDHandler(true)
            C.free(unsafe.Pointer(stat.snapshot_buffer))
        } else {
            log.Printf("Capture image failed: %d", stat)
        }
        err = stopAndCleanUp(track_params, __audio_params)
        if (0 == err) {
            log.Println("stopAndCleanUp for snapshot successful!!")
        } else {
            log.Println("stopAndCleanUp for snapshot failed!!")
        }
    } else {
        // Recording session is active, just take a pic
        var stat = C.qmmf_capture_image(qmmf_handle, __capture_params)
        if nil != stat.snapshot_buffer {
            log.Println("Capture image successful!!")
            C.free(unsafe.Pointer(stat.snapshot_buffer))
        } else {
            log.Printf("Capture image failed: %d", stat)
        }
    }
}

func powerKeyHandler() {
    if (QMMF_CLIENT != SELF) {
        return
    }

    if (QMMF_STATE != DEVICE_IDLE) {
        stopAndCleanUp(__track_params, __audio_params) // Stop and clean up before shutting down
    }

    cmd := exec.Command("/vendor/bin/sh", "-c", "setprop sys.powerctl shutdown")
    err := cmd.Run()
    if err != nil {
        log.Printf("Error shutdown failed: %v", err)
    }
}

// TODO
func wifiKeyHandler() {
}

func cameraKeyEventHandler() {
    log.Println("cameraKeyEventHandler")
    var fd, err = os.Open(CAMERA_INPUT_EVENT)
    if (err != nil) {
        log.Printf("Failed to open %s", CAMERA_INPUT_EVENT)
        return
    }
    for {
        var ev InputEvent
        buffer := make([]byte, 32)
        var n int
        n , err = fd.Read(buffer)
        if err != nil {
            log.Println("Failed to read ", err)
            continue
        }
        log.Printf("Buffer:% x\n", buffer)
        log.Println("Buffer size:", n)
        b := bytes.NewBuffer(buffer)
        err = binary.Read(b, binary.LittleEndian, &ev)
        if err != nil {
            log.Println("Failed to read event from buffer ", err)
            continue
        }
        log.Printf("Key event at Time(%d.%d), Code(%d) Value(%d)",
                   ev.Time.Sec, ev.Time.Usec, ev.Code, ev.Value)
        if (ev.Value == 1) {
            switch ev.Code {
            case RECORD_KEY:
                log.Printf("Record key event value (%d)",ev.Value)
                recordKeyHandler()
            case SNAPSHOT_KEY:
                log.Printf("Snapshot key event value (%d)",ev.Value)
                snapshotKeyHandler()
            default:
                break
            }
        }
    }
}

func systemKeyEventHandler() {
    log.Println("systemKeyEventHandler")
    var fd, err = os.Open(SYSTEM_INPUT_EVENT)
    if (err != nil) {
        log.Printf("Failed to open %s", SYSTEM_INPUT_EVENT)
        return
    }
    for {
        var ev InputEvent
        buffer := make([]byte, 32)
        var n int
        n , err = fd.Read(buffer)
        if err != nil {
            log.Println("Failed to read ", err)
            continue
        }
        log.Printf("Buffer:% x\n", buffer)
        log.Println("Buffer size:", n)
        b := bytes.NewBuffer(buffer)
        err = binary.Read(b, binary.LittleEndian, &ev)
        if err != nil {
            log.Println("Failed to read event from buffer ", err)
            continue
        }
        log.Printf("System event at Time(%d.%d), Code(%d) Value(%d)",
                   ev.Time.Sec, ev.Time.Usec, ev.Code, ev.Value)
        if (ev.Value == 1) {
            switch ev.Code {
            case POWER_KEY:
                log.Printf("Power key event value (%d)",ev.Value)
                powerKeyHandler()
            case WIFI_KEY:
                log.Printf("Wifi key event value (%d)",ev.Value)
                wifiKeyHandler()
            default:
                break
            }
        }
    }
}

func main() {
    f, err := os.OpenFile("/data/misc/qmmf/qmmf_webserver.log",
                          os.O_RDWR | os.O_CREATE | os.O_APPEND, 0666)
    if err != nil {
        fmt.Printf("error opening file: %v", err)
    }
    defer f.Close()

    log.SetOutput(f)
    log.Println("Starting webserver Android!")

    // Enable key and led handlers for reference harwdare
    dat, stat := ioutil.ReadFile("/sys/firmware/devicetree/base/model")
    if stat == nil {
        if strings.Contains(string(dat), "VRcamera") {
            log.Println("VR camera")
            go cameraKeyEventHandler()
            go systemKeyEventHandler()
            go batteryLEDHandler()
        } else {
            log.Printf("%s", dat)
        }
    } else {
        log.Printf("error opening devicetree file: %v", stat)
    }

    r := mux.NewRouter()
    C.kpi_get_mask()
    r.HandleFunc("/", RootHandler)
    r.HandleFunc("/connect", PostConnectHandler).Methods("POST")
    r.HandleFunc("/connect", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/disconnect", PostDisconnectHandler).Methods("POST")
    r.HandleFunc("/disconnect", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/startcamera", PostStartcameraHandler).Methods("POST")
    r.HandleFunc("/startcamera", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/stopcamera", PostStopcameraHandler).Methods("POST")
    r.HandleFunc("/stopcamera", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/createsession", PostCreatesessionHandler).Methods("POST")
    r.HandleFunc("/createsession", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/deletesession", PostDeletesessionHandler).Methods("POST")
    r.HandleFunc("/deletesession", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/createvideotrack", PostCreateVideotrackHandler).Methods("POST")
    r.HandleFunc("/createvideotrack", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/deletevideotrack", PostDeleteVideotrackHandler).Methods("POST")
    r.HandleFunc("/deletevideotrack", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/startsession", PostStartsessionHandler).Methods("POST")
    r.HandleFunc("/startsession", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/stopsession", PostStopsessionHandler).Methods("POST")
    r.HandleFunc("/stopsession", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/captureimage", PostCaptureImageHandler).Methods("POST")
    r.HandleFunc("/captureimage", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/createaudiotrack", PostCreateAudiotrackHandler).Methods("POST")
    r.HandleFunc("/createaudiotrack", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/deleteaudiotrack", PostDeleteAudiotrackHandler).Methods("POST")
    r.HandleFunc("/deleteaudiotrack", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/vamconfig", PostVamConfigHandler).Methods("POST")
    r.HandleFunc("/vamconfig", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/vamremoveconfig", PostVamRemoveConfigHandler).Methods("POST")
    r.HandleFunc("/vamremoveconfig", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/vamenroll", PostVamEnrollHandler).Methods("POST")
    r.HandleFunc("/vamenroll", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/vamdisenroll", PostVamDisenrollHandler).Methods("POST")
    r.HandleFunc("/vamdisenroll", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/setcameraparam", PostSetCameraParamHandler).Methods("POST")
    r.HandleFunc("/setcameraparam", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/createoverlay", PostCreateOverlayHandler).Methods("POST")
    r.HandleFunc("/createoverlay", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/deleteoverlay", PostDeleteOverlayHandler).Methods("POST")
    r.HandleFunc("/deleteoverlay", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/setoverlay", PostSetOverlayHandler).Methods("POST")
    r.HandleFunc("/setoverlay", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/removeoverlay", PostRemoveOverlayHandler).Methods("POST")
    r.HandleFunc("/removeoverlay", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/getoverlay", PostGetOverlayHandler).Methods("POST")
    r.HandleFunc("/getoverlay", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/updateoverlay", PostUpdateOverlayHandler).Methods("POST")
    r.HandleFunc("/updateoverlay", GetUnsupportedHandler).Methods("GET")
    r.HandleFunc("/createmulticamera", PostCreateMultiCameraHandler).Methods("POST")
    r.HandleFunc("/configuremulticamera", PostConfigureMultiCameraHandler).Methods("POST")
    r.HandleFunc("/dbcommand", PostDBCommandHandler).Methods("POST")
    r.HandleFunc("/dbcommand", GetUnsupportedHandler).Methods("GET")

    r.HandleFunc("/audioplayerconnect", PostAudioPlayerConnect).Methods("POST")
    r.HandleFunc("/audioplayerprepare", PostAudioPlayerPrepare).Methods("POST")
    r.HandleFunc("/audioplayerstart", PostAudioPlayerStart).Methods("POST")
    r.HandleFunc("/audioplayerstop", PostAudioPlayerStop).Methods("POST")
    r.HandleFunc("/audioplayerdelete", PostAudioPlayerDelete).Methods("POST")
    r.HandleFunc("/audioplayerdisconnect", PostAudioPlayerDisconnect).Methods("POST")

    err = http.ListenAndServe(":4000", context.ClearHandler(r))
    if err != nil {
        log.Fatal(err)
    }
    C.qmmf_close(qmmf_handle)
}
