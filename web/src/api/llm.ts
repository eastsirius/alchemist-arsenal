import api from './client'
import type {
  LLMSettings,
  LLMSettingsUpdatePayload,
  LLMTestResult,
  SmartItemClassParseResult,
  SmartItemClassTask,
} from './types'

export const llmSettingsApi = {
  get() {
    return api.get<LLMSettings>('/admin/llm-settings').then((r) => r.data)
  },
  update(payload: LLMSettingsUpdatePayload) {
    return api.put<LLMSettings>('/admin/llm-settings', payload).then((r) => r.data)
  },
  test(payload: LLMSettingsUpdatePayload) {
    return api.post<LLMTestResult>('/admin/llm-settings/test', payload).then((r) => r.data)
  },
}

export const smartItemClassesApi = {
  parse(
    workspaceId: number,
    input: { text: string; images: File[] },
    options?: { timeoutMs?: number },
  ) {
    const form = new FormData()
    form.append('text', input.text)
    for (const image of input.images) {
      form.append('images', image, image.name)
    }
    return api
      .post<SmartItemClassParseResult>(
        `/workspaces/${workspaceId}/smart-item-classes/parse`,
        form,
        { timeout: options?.timeoutMs ?? 120000 },
      )
      .then((r) => r.data)
  },
  submitTask(workspaceId: number, input: { text: string; images: File[] }) {
    const form = new FormData()
    form.append('text', input.text)
    for (const image of input.images) {
      form.append('images', image, image.name)
    }
    return api
      .post<SmartItemClassTask>(
        `/workspaces/${workspaceId}/smart-item-classes/parse-tasks`,
        form,
        { timeout: 600000 },
      )
      .then((r) => r.data)
  },
  getTask(workspaceId: number, taskId: string) {
    return api
      .get<SmartItemClassTask>(
        `/workspaces/${workspaceId}/smart-item-classes/parse-tasks/${encodeURIComponent(taskId)}`,
      )
      .then((r) => r.data)
  },
  cancelTask(workspaceId: number, taskId: string) {
    return api
      .delete<SmartItemClassTask>(
        `/workspaces/${workspaceId}/smart-item-classes/parse-tasks/${encodeURIComponent(taskId)}`,
      )
      .then((r) => r.data)
  },
}
