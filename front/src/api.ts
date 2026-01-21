export interface LoginRequest {
    ak: string
    sk: string
}

export interface LoginResponse {
    sessionId: string
    ak: string
    expiresAt: string
}

export interface TranscodeTask {
    id: string
    source: string
    sourceType: string
    outputRelPath: string
    outputUrl: string
    callbackUrl: string
    outputPreset: string
    videoWidth: number
    videoHeight: number
    videoBitrate: string
    audioBitrate: string
    priority: number
    paused: boolean
    status: string
    progress: number
    errorMessage: string
    createdAt: string
    updatedAt: string
}

export interface CreateTaskRequest {
    source: string
    callbackUrl: string
    outputPreset?: string
    videoWidth?: number
    videoHeight?: number
    videoBitrate?: string
    audioBitrate?: string
    priority?: number
}

export interface UpdatePriorityRequest {
    priority: number
}

async function request<T>(
    input: RequestInfo,
    init?: RequestInit,
): Promise<T> {
    const resp = await fetch(input, {
        credentials: 'include',
        headers: {
            'Content-Type': 'application/json',
            ...(init && init.headers),
        },
        ...init,
    })

    if (!resp.ok) {
        const text = await resp.text()
        let j = JSON.parse(text)
        if (j) {
            throw new Error(j.error)
        }
        throw new Error(text || resp.statusText)
    }

    if (resp.status === 204) {
        return undefined as T
    }

    return (await resp.json()) as T
}

const API_BASE = '/api'

export const api = {
    login(data: LoginRequest) {
        return request<LoginResponse>(`${API_BASE}/auth/login`, {
            method: 'POST',
            body: JSON.stringify(data),
        })
    },
    logout() {
        return request<{ message: string }>(`${API_BASE}/auth/logout`, {
            method: 'POST',
        })
    },
    me() {
        return request<{ ak: string; clientId: string }>(`${API_BASE}/auth/me`)
    },
    listTasks() {
        return request<TranscodeTask[]>(`${API_BASE}/transcode/tasks`)
    },
    createTask(data: CreateTaskRequest) {
        return request<{ taskId: string }>(`${API_BASE}/transcode/tasks`, {
            method: 'POST',
            body: JSON.stringify(data),
        })
    },
    deleteTask(id: string) {
        return request<{ message: string }>(`${API_BASE}/transcode/tasks/${id}`, {
            method: 'DELETE',
        })
    },
    pauseTask(id: string) {
        return request<{ message: string }>(`${API_BASE}/transcode/tasks/${id}/pause`, {
            method: 'POST',
        })
    },
    resumeTask(id: string) {
        return request<{ message: string }>(`${API_BASE}/transcode/tasks/${id}/resume`, {
            method: 'POST',
        })
    },
    updatePriority(id: string, priority: number) {
        return request<{ message: string }>(`${API_BASE}/transcode/tasks/${id}/priority`, {
            method: 'PUT',
            body: JSON.stringify({priority} satisfies UpdatePriorityRequest),
        })
    },
    forceRun(id: string) {
        return request<{ message: string }>(`${API_BASE}/transcode/tasks/${id}/force`, {
            method: 'POST',
        })
    },
}
