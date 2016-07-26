/*
* Copyright (c) 2016, The Linux Foundation. All rights reserved.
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
#ifndef QUEUE_H
#define QUEUE_H

#include <stdint.h>
#include <pthread.h>

//#define DEBUG_PACKETNO
#define POP_WAIT_DELAY 10000 /* us */

typedef enum QueueType {
  REALTIME = 0,
  COMPLETE,
  UNKNOWN_TYPE
} QueueType;

typedef struct AVPacket {
  uint8_t* data;
  size_t size;
  int64_t timestamp;
#ifdef DEBUG_PACKETNO
  int number;
#endif /* DEBUG_PACKETNO */
} AVPacket;

typedef struct node {
  struct node* prev;
  struct node* next;
  void* data;
} node_t;

typedef struct queue {
  pthread_mutex_t mutex;
  pthread_cond_t condv;
  node_t* head_node;
  QueueType type;
  int max_size;
  int queue_size;
  bool overflow;
  int delay;
  char* pps;
  int ppsLength;
  bool ispps;
} que_t;

#ifdef __cplusplus
extern "C" {
#endif

extern int queue_init(que_t** p, QueueType queuetype, int queuesize,
                      int delayCount);
extern int queue_push_head(que_t* p, void* data);
extern void* queue_pop_tail(que_t* p);
extern int queue_size(que_t* p);
extern void queue_abort(que_t* p, void (*func)(void*));
extern void queue_wake(que_t* p);
extern void queue_free(que_t** p, void (*func)(void*));
extern void free_AVPacket(void* databuf);

#ifdef __cplusplus
}
#endif
#endif /* QUEUE_H */
