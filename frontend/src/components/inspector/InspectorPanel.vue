<script lang="ts" setup>
import { ref, computed, watch } from 'vue'
import { useServerStore } from '../../stores/server'
import { models } from '../../../wailsjs/go/models'
import BodyViewer from '../shared/BodyViewer.vue'

const serverStore = useServerStore()
const activeTab = ref<'headers' | 'body' | 'query'>('headers')

const selectedLog = computed(() => serverStore.selectedLog)

// Full log details (fetched on-demand)
const fullLog = ref<models.RequestLog | null>(null)
const isLoadingDetails = ref(false)

// Fetch full log details when a log is selected
watch(selectedLog, async (newLog) => {
  if (newLog) {
    isLoadingDetails.value = true
    fullLog.value = await serverStore.getLogDetails(newLog.id)
    isLoadingDetails.value = false
  } else {
    fullLog.value = null
  }
}, { immediate: true })

function formatHeaders(headers: Record<string, string[]>): { key: string; value: string }[] {
  const result: { key: string; value: string }[] = []
  for (const [key, values] of Object.entries(headers)) {
    for (const value of values) {
      result.push({ key, value })
    }
  }
  return result
}

function formatQueryParams(params: Record<string, string[]>): { key: string; value: string }[] {
  const result: { key: string; value: string }[] = []
  for (const [key, values] of Object.entries(params)) {
    for (const value of values) {
      result.push({ key, value })
    }
  }
  return result
}

function formatTimestamp(timestamp: string): string {
  const date = new Date(timestamp)
  return date.toLocaleString()
}

function formatMs(ms: number): string {
  return `${ms}ms`
}
</script>

<template>
  <div class="h-full flex flex-col">
    <!-- Header -->
    <div class="p-3 border-b border-gray-700 flex-shrink-0">
      <h2 class="text-lg font-semibold text-white">Request Inspector</h2>
    </div>

    <!-- Empty State -->
    <div v-if="!selectedLog" class="flex-1 flex items-center justify-center">
      <div class="text-center text-gray-500">
        <svg class="w-16 h-16 mx-auto mb-4 opacity-50" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5"
                d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5"
                d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
        </svg>
        <p class="text-lg">No request selected</p>
        <p class="text-sm mt-1">Click a request in the log to inspect it</p>
      </div>
    </div>

    <!-- Inspector Content -->
    <template v-else>
      <!-- Loading State -->
      <div v-if="isLoadingDetails" class="flex-1 flex items-center justify-center">
        <div class="text-center text-gray-500">
          <p class="text-lg">Loading request details...</p>
        </div>
      </div>

      <!-- Request Details -->
      <template v-else-if="fullLog">
      <!-- Request Summary -->
      <div class="p-3 bg-gray-800/50 border-b border-gray-700 flex-shrink-0">
        <div class="flex items-center gap-2 mb-2">
          <span class="px-2 py-0.5 bg-blue-600 rounded text-xs font-bold text-white">
            {{ fullLog.client_request?.method || 'N/A' }}
          </span>
          <span class="px-2 py-0.5 bg-gray-700 rounded text-xs font-mono text-gray-300">
            {{ fullLog.client_response?.status_code || 'N/A' }}
          </span>
          <span v-if="fullLog.backend_response" class="px-2 py-0.5 bg-gray-700 rounded text-xs font-mono text-gray-300">
            Backend: {{ fullLog.backend_response.status_code }}
          </span>
        </div>
        <p class="text-sm text-gray-300 font-mono break-all mb-1">
          {{ fullLog.client_request?.full_url || fullLog.client_request?.path || 'N/A' }}
        </p>
        <p v-if="fullLog.backend_request" class="text-sm text-gray-400 font-mono break-all">
          <span class="text-gray-500">Backend:</span> {{ fullLog.backend_request.full_url || 'N/A' }}
        </p>
        <div class="mt-2 flex items-center gap-4 text-xs text-gray-500">
          <span>{{ formatTimestamp(selectedLog.timestamp) }}</span>
          <span>{{ fullLog.client_request?.source_ip || 'N/A' }}</span>
          <span>{{ fullLog.client_request?.protocol || 'N/A' }}</span>
          <span v-if="fullLog.client_response" class="text-blue-400">
            Client RTT: {{ formatMs(fullLog.client_response.rtt_ms || 0) }}
          </span>
          <span v-if="fullLog.backend_response" class="text-green-400">
            Backend RTT: {{ formatMs(fullLog.backend_response.rtt_ms || 0) }}
          </span>
        </div>
      </div>

      <!-- Tabs -->
      <div class="flex border-b border-gray-700 flex-shrink-0">
        <button
          @click="activeTab = 'headers'"
          :class="[
            'px-4 py-2 text-sm font-medium transition-colors',
            activeTab === 'headers'
              ? 'text-blue-400 border-b-2 border-blue-400'
              : 'text-gray-400 hover:text-gray-300'
          ]"
        >
          Headers
          <span class="ml-1 px-1.5 py-0.5 bg-gray-700 rounded text-xs">
            {{ Object.keys(fullLog.client_request?.headers || {}).length }}
          </span>
        </button>
        <button
          @click="activeTab = 'body'"
          :class="[
            'px-4 py-2 text-sm font-medium transition-colors',
            activeTab === 'body'
              ? 'text-blue-400 border-b-2 border-blue-400'
              : 'text-gray-400 hover:text-gray-300'
          ]"
        >
          Body
          <span v-if="fullLog.client_request?.body" class="ml-1 px-1.5 py-0.5 bg-gray-700 rounded text-xs">
            {{ fullLog.client_request.body.length }}
          </span>
        </button>
        <button
          @click="activeTab = 'query'"
          :class="[
            'px-4 py-2 text-sm font-medium transition-colors',
            activeTab === 'query'
              ? 'text-blue-400 border-b-2 border-blue-400'
              : 'text-gray-400 hover:text-gray-300'
          ]"
        >
          Query
          <span class="ml-1 px-1.5 py-0.5 bg-gray-700 rounded text-xs">
            {{ Object.keys(fullLog.client_request?.query_params || {}).length }}
          </span>
        </button>
      </div>

      <!-- Tab Content -->
      <div class="flex-1 overflow-y-auto p-3">
        <!-- Headers Tab -->
        <div v-if="activeTab === 'headers'" class="space-y-1">
          <div
            v-for="(header, index) in formatHeaders(fullLog.client_request?.headers || {})"
            :key="index"
            class="flex gap-2 py-1 border-b border-gray-800 last:border-0"
          >
            <span class="text-blue-400 text-sm font-medium flex-shrink-0">{{ header.key }}:</span>
            <span class="text-gray-300 text-sm break-all">{{ header.value }}</span>
          </div>
          <div v-if="Object.keys(fullLog.client_request?.headers || {}).length === 0" class="text-gray-500 text-sm">
            No headers
          </div>
        </div>

        <!-- Body Tab -->
        <div v-if="activeTab === 'body'" class="flex flex-col h-full">
          <BodyViewer
            :body="fullLog.client_request?.body"
            :headers="fullLog.client_request?.headers"
            expand-title="Request Body"
          />
        </div>

        <!-- Query Tab -->
        <div v-if="activeTab === 'query'" class="space-y-1">
          <div
            v-for="(param, index) in formatQueryParams(fullLog.client_request?.query_params || {})"
            :key="index"
            class="flex gap-2 py-1 border-b border-gray-800 last:border-0"
          >
            <span class="text-purple-400 text-sm font-medium flex-shrink-0">{{ param.key }}:</span>
            <span class="text-gray-300 text-sm break-all">{{ param.value }}</span>
          </div>
          <div v-if="Object.keys(fullLog.client_request?.query_params || {}).length === 0" class="text-gray-500 text-sm">
            No query parameters
          </div>
        </div>
      </div>

      </template>
    </template>
  </div>
</template>
