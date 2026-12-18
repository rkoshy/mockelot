<script lang="ts" setup>
import { ref, computed, watch } from 'vue'
import FormatterSelector from './FormatterSelector.vue'
import PrometheusViewer from './PrometheusViewer.vue'
import BodyEditorModal from './BodyEditorModal.vue'
import { formatContent, detectContentType, supportsFormatting } from '../../utils/formatter'
import { isPrometheusMetrics } from '../../utils/prometheus-formatter'

interface Props {
  body?: string
  headers?: Record<string, string[]>
  expandTitle?: string
}

const props = withDefaults(defineProps<Props>(), {
  expandTitle: 'Body',
})

const isRaw = ref(false)
const formattedBody = ref('')
const formatterOverride = ref('')
const viewMode = ref<'text' | 'table'>('text')
const showExpandModal = ref(false)

const headerContentType = computed(() => {
  if (!props.headers) return ''
  for (const [key, values] of Object.entries(props.headers)) {
    if (key.toLowerCase() === 'content-type' && values.length > 0) {
      return values[0]
    }
  }
  return ''
})

const detectedContentType = computed(() => {
  if (!props.body) return ''
  return headerContentType.value || detectContentType(props.body)
})

const effectiveContentType = computed(() => {
  return formatterOverride.value || detectedContentType.value
})

const canFormat = computed(() => supportsFormatting(effectiveContentType.value))

const isPrometheus = computed(() => {
  if (!props.body) return false
  const type = effectiveContentType.value.toLowerCase()
  return type.includes('version=0.0.4') ||
         type === 'application/openmetrics-text' ||
         isPrometheusMetrics(props.body)
})

async function doFormat() {
  if (!props.body || !canFormat.value) return
  try {
    formattedBody.value = await formatContent(props.body, effectiveContentType.value)
  } catch {
    formattedBody.value = props.body
  }
}

const displayBody = computed(() => {
  if (!props.body) return ''
  if (isRaw.value || !canFormat.value) {
    return props.body
  }
  return formattedBody.value || props.body
})

watch(() => props.body, async () => {
  isRaw.value = false
  formatterOverride.value = ''
  viewMode.value = 'text'
  if (canFormat.value) {
    await doFormat()
  }
}, { immediate: true })

watch(formatterOverride, async () => {
  if (!isRaw.value && canFormat.value) {
    await doFormat()
  }
})
</script>

<template>
  <div class="flex flex-col h-full">
    <div v-if="body" class="flex flex-col flex-1 min-h-0">
      <div class="flex items-center justify-between mb-2 flex-shrink-0">
        <div class="flex items-center gap-2 flex-wrap">
          <span v-if="detectedContentType" class="px-2 py-0.5 bg-gray-700 rounded text-xs text-gray-400 font-mono">
            {{ detectedContentType }}
          </span>
          <FormatterSelector v-model="formatterOverride" />
          <div v-if="isPrometheus" class="flex items-center bg-gray-700 rounded overflow-hidden">
            <button
              @click="viewMode = 'text'"
              :class="[
                'px-2 py-0.5 text-xs transition-colors',
                viewMode === 'text' ? 'bg-blue-600 text-white' : 'text-gray-300 hover:bg-gray-600'
              ]"
            >
              Text
            </button>
            <button
              @click="viewMode = 'table'"
              :class="[
                'px-2 py-0.5 text-xs transition-colors',
                viewMode === 'table' ? 'bg-blue-600 text-white' : 'text-gray-300 hover:bg-gray-600'
              ]"
            >
              Table
            </button>
          </div>
          <button
            v-if="canFormat && viewMode === 'text'"
            @click="isRaw = !isRaw"
            :class="[
              'px-2 py-0.5 rounded text-xs transition-colors',
              isRaw ? 'bg-gray-700 text-gray-400' : 'bg-blue-600 text-white'
            ]"
          >
            {{ isRaw ? 'Raw' : 'Formatted' }}
          </button>
        </div>
        <button
          @click="showExpandModal = true"
          class="px-2 py-0.5 bg-gray-700 hover:bg-gray-600 rounded text-xs text-gray-300 transition-colors flex items-center gap-1 flex-shrink-0"
        >
          <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8V4m0 0h4M4 4l5 5m11-1V4m0 0h-4m4 0l-5 5M4 16v4m0 0h4m-4 0l5-5m11 5l-5-5m5 5v-4m0 4h-4" />
          </svg>
          Expand
        </button>
      </div>
      <div
        v-if="isPrometheus && viewMode === 'table'"
        class="bg-gray-900 rounded p-3 flex-1 overflow-auto"
      >
        <PrometheusViewer :content="body" />
      </div>
      <div v-else class="bg-gray-900 rounded p-3 flex-1 overflow-auto">
        <pre class="text-xs text-gray-300 font-mono whitespace-pre-wrap break-all">{{ displayBody }}</pre>
      </div>
    </div>
    <div v-else class="text-gray-500 text-xs">
      No body content
    </div>
    <BodyEditorModal
      v-if="body"
      :model-value="body"
      v-model:visible="showExpandModal"
      :content-type="effectiveContentType"
      :read-only="true"
      :title="expandTitle"
    />
  </div>
</template>
