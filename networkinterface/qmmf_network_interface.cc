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

#define LOG_TAG "NetworkInterface"

#include <arpa/inet.h>
#include <errno.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <utils/Log.h>

#include <string>

#include "QCMAP_Client.h"

#include "qmmf_network_interface.h"

#define NETWORK_INTF_LOGD(fmt, args...) ALOGD(fmt, ##args)
#define NETWORK_INTF_LOGI(fmt, args...) ALOGI(fmt, ##args)
#define NETWORK_INTF_LOGV(fmt, args...) ALOGV(fmt, ##args)
#define NETWORK_INTF_LOGE(fmt, args...) ALOGE(fmt, ##args)
#define UNUSED(expr) do { (void)(expr); } while (0)

using std::string;

namespace qmmf {
namespace networkinterface {

class QCMAPInterface {
 public:
  QCMAPInterface();
  ~QCMAPInterface();

  int32_t EnableWifiAPMode();
  int32_t EnableWifiSTAMode();
  int32_t EnableWifiAPSTAMode();
  int32_t DisableWifiMode();

 private:
  int32_t GetMobileAPStatus();
  uint32_t ParseIP(const string scan_string, in_addr *addr);
  int32_t SetLANConfig();
  void SetGuestProfile();

  int32_t EnableMobileAP();
  int32_t EnableAlwaysOnWlan();

  static void QcmapMsgHandler(qmi_client_type user_handle, unsigned int msg_id,
                              void *ind_buf, unsigned int ind_buf_len,
                              void *ind_cb_data);

  /* The pointer to create an instance QCMAP Client */
  QCMAP_Client *qcmap_client_;

  /* The variable to capture error code returned from QCMAP */
  qmi_error_type_v01 qmi_err_num_;

  /* The variable to configure lan settings in QCMAP Client */
  qcmap_msgr_lan_config_v01 lan_config_;

  /* The variable to configure station mode settings in QCMAP Client */
  qcmap_msgr_station_mode_config_v01 station_config_;

  /* The variable to configure guest profile of QCMAP Client */
  qcmap_msgr_guest_profile_config_v01 guest_profile_;
};

static const string gw_ip = "192.168.1.111";
static const string net_mask = "255.255.255.0";
static const string dhcp_start_ip = "192.168.1.112";
static const string dhcp_end_ip = "192.168.1.200";
static const int dhcp_lease_time = 120;

void QCMAPInterface::QcmapMsgHandler(
    qmi_client_type user_handle, /* QMI user handle       */
    unsigned int msg_id,         /* Indicator message ID  */
    void *ind_buf,               /* Raw indication data   */
    unsigned int ind_buf_len,    /* Raw data length       */
    void *ind_cb_data            /* User call back handle */
    ) {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  UNUSED(user_handle);
  UNUSED(msg_id);
  UNUSED(ind_buf);
  UNUSED(ind_buf_len);
  UNUSED(ind_cb_data);
  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return;
}

QCMAPInterface::QCMAPInterface() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  qcmap_client_ = new QCMAP_Client(QcmapMsgHandler);
  NETWORK_INTF_LOGD("%s: Exit", __func__);
}

QCMAPInterface::~QCMAPInterface() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  if (qcmap_client_ != nullptr) {
    delete qcmap_client_;
    qcmap_client_ = nullptr;
  }
  NETWORK_INTF_LOGD("%s: Exit", __func__);
}

int32_t QCMAPInterface::GetMobileAPStatus() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);

  qcmap_msgr_mobile_ap_status_enum_v01 status;
  if (!qcmap_client_->GetMobileAPStatus(&status, &qmi_err_num_)) {
    NETWORK_INTF_LOGI("%s: Get Mobile AP status failed with error: 0x%x",
        __func__, qmi_err_num_);
    return -EPERM;
  }

  if (status == QCMAP_MSGR_MOBILE_AP_STATUS_CONNECTED_V01) {
    NETWORK_INTF_LOGI("%s: Mobile AP is Connected", __func__);
  } else if (status == QCMAP_MSGR_MOBILE_AP_STATUS_DISCONNECTED_V01) {
    NETWORK_INTF_LOGE("%s: Mobile AP is Disconnected", __func__);
    return 1;
  }

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}

uint32_t QCMAPInterface::ParseIP(const string scan_string, in_addr *addr) {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  if (inet_aton(scan_string.c_str(), addr) <= 0) {
    NETWORK_INTF_LOGE("%s: Parse IP failed", __func__);
    return -EPERM;
  }
  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return ntohl(addr->s_addr);;
}

int32_t QCMAPInterface::EnableMobileAP() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  qmi_err_num_ = QMI_ERR_NONE_V01;

  if(GetMobileAPStatus() != 0) {
    if (!qcmap_client_->EnableMobileAP(&qmi_err_num_)) {
      NETWORK_INTF_LOGE("%s: Enable Mobile AP failed with error: 0x%x",
          __func__, qmi_err_num_);
      return -EPERM;
    }
    NETWORK_INTF_LOGI("%s: Enabled Mobile AP", __func__);
  } else {
    NETWORK_INTF_LOGI("%s: Mobile AP already connected", __func__);
  }

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}

int32_t QCMAPInterface::EnableAlwaysOnWlan() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  qmi_err_num_ = QMI_ERR_NONE_V01;
  boolean wlan_always_on_status = false;

  if(!qcmap_client_->GetAlwaysOnWLAN(&wlan_always_on_status, &qmi_err_num_)) {
    NETWORK_INTF_LOGE("%s: Get Always On wlan failed with error: 0x%x",
        __func__, qmi_err_num_);
    return -EPERM;
  }

  if(!wlan_always_on_status) {
    if (!qcmap_client_->SetAlwaysOnWLAN(true, &qmi_err_num_)) {
      NETWORK_INTF_LOGE("%s: Set Always On WLAN failed with error: 0x%x",
          __func__, qmi_err_num_);
      return -EPERM;
    }
    NETWORK_INTF_LOGI("%s: WLAN always ON is set", __func__);
  } else {
    NETWORK_INTF_LOGI("%s: WLAN always ON is already set", __func__);
  }
   NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}

int32_t QCMAPInterface::SetLANConfig() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  in_addr addr;
  memset(&addr, 0, sizeof(in_addr));
  memset(&lan_config_, 0, sizeof(qcmap_msgr_lan_config_v01));

  lan_config_.gw_ip = ParseIP(gw_ip, &addr);
  lan_config_.netmask = ParseIP(net_mask, &addr);
  lan_config_.enable_dhcp = 1;
  lan_config_.dhcp_config.dhcp_start_ip = ParseIP(dhcp_start_ip, &addr);
  lan_config_.dhcp_config.dhcp_end_ip = ParseIP(dhcp_end_ip, &addr);
  lan_config_.dhcp_config.lease_time = dhcp_lease_time;

  if (!qcmap_client_->SetLANConfig(lan_config_, &qmi_err_num_)) {
    NETWORK_INTF_LOGE("%s: SetLanConfig failed with error code: 0x%x", __func__,
        qmi_err_num_);
    return -EPERM;
  }

  if (qmi_err_num_ ==  QMI_ERR_NONE_V01) {
    NETWORK_INTF_LOGI("%s: LAN Config Set Successfully", __func__);
  } else {
    if (qmi_err_num_ == QMI_ERR_INVALID_ARG_V01) {
      NETWORK_INTF_LOGE("%s: SSID1 (AP Mode) DHCP Address Range provided is invalid, Minimum range is 7",
          __func__);
      NETWORK_INTF_LOGE("%s: Setting AP DHCP address to default values which are derived from AP Gateway Addr",
          __func__);
    } else {
      NETWORK_INTF_LOGE("%s: LAN Config set fails, Error: 0x%x", __func__,
          qmi_err_num_);
    }
    return -EPERM;
  }

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}

void QCMAPInterface::SetGuestProfile() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  memset(&guest_profile_, 0, sizeof(qcmap_msgr_guest_profile_config_v01));
  guest_profile_.guest_ap_profile[QCMAP_MSGR_GUEST_AP_ONE_V01] =
      QCMAP_MSGR_ACCESS_PROFILE_MIN_ENUM_VAL_V01;
  guest_profile_.guest_ap_profile[QCMAP_MSGR_GUEST_AP_TWO_V01] =
      QCMAP_MSGR_ACCESS_PROFILE_MIN_ENUM_VAL_V01;
  guest_profile_.guest_ap_profile[QCMAP_MSGR_GUEST_AP_THREE_V01] =
      QCMAP_MSGR_ACCESS_PROFILE_MIN_ENUM_VAL_V01;
  NETWORK_INTF_LOGD("%s: Exit", __func__);
}

int32_t QCMAPInterface::EnableWifiAPMode() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  if(qcmap_client_ == nullptr) {
    NETWORK_INTF_LOGE("%s: QCMAP Client doesn't exist", __func__);
    return -EPERM;
  }
  qmi_err_num_ = QMI_ERR_NONE_V01;

  if (EnableMobileAP() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to Enable Mobile AP", __func__);
    return -EPERM;
  }

  if (EnableAlwaysOnWlan() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to Enable Always Wlan ON", __func__);
    return -EPERM;
  }

  memset(&station_config_, 0, sizeof(qcmap_msgr_station_mode_config_v01));
  SetGuestProfile();
  if (qcmap_client_->qmi_qcmap_msgr_handle == 0) {
    NETWORK_INTF_LOGE("%s: Couldn't setup Qcmap client", __func__);
    return -EPERM;
  }

  if (SetLANConfig() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to SetLANConfig", __func__);
    return -EPERM;
  }

  if (!qcmap_client_->SetWLANConfig(QCMAP_MSGR_WLAN_MODE_AP_V01,
                                   QCMAP_MSGR_ACCESS_PROFILE_MIN_ENUM_VAL_V01,
                                   station_config_, &qmi_err_num_,
                                   &guest_profile_)) {
    NETWORK_INTF_LOGE("%s: Set WLAN Config failed with error: 0x%x", __func__,
        qmi_err_num_);
    return -EPERM;
  }

  NETWORK_INTF_LOGD("%s: WLAN Config Set Successfully", __func__);

  if (!qcmap_client_->EnableWLAN(&qmi_err_num_)) {
    NETWORK_INTF_LOGE("%s: Enable WLAN failed with error: 0x%x", __func__,
        qmi_err_num_);
    return -EPERM;
  }
  NETWORK_INTF_LOGI("%s: WLAN Enabled Successfully", __func__);

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}

int32_t QCMAPInterface::EnableWifiSTAMode() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  if(qcmap_client_ == nullptr) {
    NETWORK_INTF_LOGE("%s: QCMAP Client doesn't exist", __func__);
    return -EPERM;
  }
  qmi_err_num_ = QMI_ERR_NONE_V01;

  if(EnableMobileAP() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to Enable Mobile AP", __func__);
    return -EPERM;
  }

  if(EnableAlwaysOnWlan() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to Enable Always Wlan ON", __func__);
    return -EPERM;
  }

  memset(&station_config_, 0, sizeof(qcmap_msgr_station_mode_config_v01));
  SetGuestProfile();
  station_config_.conn_type = QCMAP_MSGR_STA_CONNECTION_DYNAMIC_V01;
  station_config_.ap_sta_bridge_mode = 0;

  if (!qcmap_client_->SetWLANConfig(QCMAP_MSGR_WLAN_MODE_STA_ONLY_V01,
                                   QCMAP_MSGR_ACCESS_PROFILE_MIN_ENUM_VAL_V01,
                                   station_config_, &qmi_err_num_,
                                   &guest_profile_)) {
    NETWORK_INTF_LOGE("%s: Set WLAN Config failed with error: 0x%x", __func__,
        qmi_err_num_);
    return -EPERM;
  }

  NETWORK_INTF_LOGD("%s: WLAN Config Set Successfully", __func__);

  if (!qcmap_client_->EnableWLAN(&qmi_err_num_)) {
    NETWORK_INTF_LOGE("%s: Enable WLAN failed with error: 0x%x", __func__,
        qmi_err_num_);
    return -EPERM;
  }
  NETWORK_INTF_LOGI("%s: WLAN Enabled Successfully", __func__);

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}

int32_t QCMAPInterface::EnableWifiAPSTAMode() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  if(qcmap_client_ == nullptr) {
    NETWORK_INTF_LOGE("%s: QCMAP Client doesn't exist", __func__);
    return -EPERM;
  }
  qmi_err_num_ = QMI_ERR_NONE_V01;

  if (EnableMobileAP() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to Enable Mobile AP", __func__);
    return -EPERM;
  }

  if (EnableAlwaysOnWlan() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to Enable Always Wlan ON", __func__);
    return -EPERM;
  }

  memset(&station_config_, 0, sizeof(qcmap_msgr_station_mode_config_v01));
  SetGuestProfile();

  if (SetLANConfig() != 0) {
    NETWORK_INTF_LOGE("%s: Failed to SetLANConfig", __func__);
    return -EPERM;
  }

  station_config_.conn_type = QCMAP_MSGR_STA_CONNECTION_DYNAMIC_V01;
  station_config_.ap_sta_bridge_mode = 0;

  if (!qcmap_client_->SetWLANConfig(QCMAP_MSGR_WLAN_MODE_AP_STA_V01,
                                   QCMAP_MSGR_ACCESS_PROFILE_MIN_ENUM_VAL_V01,
                                   station_config_, &qmi_err_num_,
                                   &guest_profile_)) {
    NETWORK_INTF_LOGE("%s: Set WLAN Config failed with error: 0x%x", __func__,
        qmi_err_num_);
    return -EPERM;
  }

  NETWORK_INTF_LOGD("%s: WLAN Config Set Successfully", __func__);

  if (!qcmap_client_->EnableWLAN(&qmi_err_num_)) {
    NETWORK_INTF_LOGE("%s: Enable WLAN failed with error: 0x%x", __func__,
        qmi_err_num_);
    return -EPERM;
  }
  NETWORK_INTF_LOGI("%s: WLAN Enabled Successfully", __func__);

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}

int32_t QCMAPInterface::DisableWifiMode() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);

  if (!qcmap_client_) {
    NETWORK_INTF_LOGE("%s: QCMAP Object destroyed before disabling AP mode", __func__);
    return -EPERM;
  }

  if (GetMobileAPStatus() == 0) {
    if (!qcmap_client_->DisableMobileAP(&qmi_err_num_)) {
      NETWORK_INTF_LOGE("%s: Disable Mobile AP failed with error: 0x%x",
          __func__, qmi_err_num_);
      return -EPERM;
    }
    NETWORK_INTF_LOGI("%s: Disabled Mobile AP", __func__);
  }

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return 0;
}
}  // namespace networkinterface
}  // namespace qmmf

using namespace qmmf::networkinterface;

void* QmmfNetworkInterfaceOpen() {
  NETWORK_INTF_LOGD("%s: Enter", __func__);
  QCMAPInterface* qcmap_intf = new QCMAPInterface();
  if (nullptr == qcmap_intf) {
    NETWORK_INTF_LOGE("%s: No memory!", __func__);
    return nullptr;
  }
  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return static_cast<void*>(qcmap_intf);
}

void QmmfNetworkInterfaceClose(void* qcmap_intf) {
  NETWORK_INTF_LOGD("%s: Enter", __func__);

  delete static_cast<QCMAPInterface*>(qcmap_intf);

  NETWORK_INTF_LOGD("%s: Exit", __func__);
  return;
}

int32_t EnableWifiAP(void* qcmap_intf) {
  NETWORK_INTF_LOGD("%s: TRACE", __func__);
  return static_cast<QCMAPInterface*>(qcmap_intf)->EnableWifiAPMode();
}

int32_t EnableWifiSTA(void* qcmap_intf) {
  NETWORK_INTF_LOGD("%s: TRACE", __func__);
  return static_cast<QCMAPInterface*>(qcmap_intf)->EnableWifiSTAMode();
}

int32_t EnableWifiAPSTA(void* qcmap_intf) {
  NETWORK_INTF_LOGD("%s: TRACE", __func__);
  return static_cast<QCMAPInterface*>(qcmap_intf)->EnableWifiAPSTAMode();
}

int32_t DisableWifi(void* qcmap_intf) {
  NETWORK_INTF_LOGD("%s: TRACE", __func__);
  return static_cast<QCMAPInterface*>(qcmap_intf)->DisableWifiMode();
}