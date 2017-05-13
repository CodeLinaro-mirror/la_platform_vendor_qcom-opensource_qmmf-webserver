/*
 * Copyright (c) 2017, The Linux Foundation. All rights reserved.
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

'use strict'
import { sendGetRecording, sendPostRecording } from 'src/ajax'

export const GET_REQUEST_RECORDING = 'GET_REQUEST_RECORDING'

export const GET_RECEIVE_RECORDING = 'GET_RECEIVE_RECORDING'

export const POST_REQUEST_RECORDING = 'POST_REQUEST_RECORDING'

export const POST_RECEIVE_RECORDING = 'POST_RECEIVE_RECORDING'

export const CHANGE_RECORDING_STATUS = 'CHANGE_RECORDING_STATUS'

export function getRequestRecording () {
  return {
    type: GET_REQUEST_RECORDING
  }
}

export function getReceiveRecording (data) {
  return {
    type: GET_RECEIVE_RECORDING,
    payload: data
  }
}

export function postRequestRecording () {
  return {
    type: POST_REQUEST_RECORDING
  }
}

export function postReceiveRecording (data) {
  return {
    type: POST_RECEIVE_RECORDING,
    payload: data
  }
}

export function changeRecordStatus (status) {
  return {
    type: CHANGE_RECORDING_STATUS,
    payload: status
  }
}

export function getRecording () {
  return dispatch => {
    dispatch(getRequestRecording())
    return sendGetRecording().then(data => {
      dispatch(getReceiveRecording(data))
    })
  }
}

export function startRecording () {
  const status = true
  return dispatch => {
    dispatch(postRequestRecording())
    return sendPostRecording(status).then(data => {
      if (data.status) {
        dispatch(postReceiveRecording())
        dispatch(changeRecordStatus(status))
      }
    })
  }
}

export function stopRecording () {
  const status = false
  return dispatch => {
    dispatch(postRequestRecording())
    return sendPostRecording(status).then(data => {
      if (data.status) {
        dispatch(postReceiveRecording())
        dispatch(changeRecordStatus(status))
      }
    })
  }
}

const initialState = {
  isFecthing: false,
  isActive: false,
  recordingStatus: false
}

export default function recordingReducer (state = initialState, action) {
  switch (action.type) {
    case GET_REQUEST_RECORDING:
    case POST_REQUEST_RECORDING:
      return Object.assign({}, state, { isFetching: true })
      break
    case POST_RECEIVE_RECORDING:
      return Object.assign({}, state, { isFetching: false })
      break
    case CHANGE_RECORDING_STATUS:
      return Object.assign({}, state, { recordingStatus: action.payload })
    case GET_RECEIVE_RECORDING:
      return Object.assign({}, state, { recordingStatus: action.payload.status, isFetching: false })
    default:
      return state
      break
  }
}
