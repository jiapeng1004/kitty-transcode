export interface LoginRequest {
    ak: string
    sk: string
}

export interface LoginResponse {
    session_id: string
    ak: string
    expires_at: string
}

export interface TranscodeTask {
    id: string
    source: string
    source_type: string
    output_rel_path: string
    output_url: string
    callback_url: string
    output_preset: string
    video_width: number
    video_height: number
    video_bitrate: string
    audio_bitrate: string
    priority: number
    paused: boolean
    status: string
    progress: number
    error_message: string
    created_at: string
    updated_at: string
}

export interface CreateTaskRequest {
    source: string
    callback_url: string
    output_preset?: string
    video_width?: number
    video_height?: number
    video_bitrate?: string
    audio_bitrate?: string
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
        return request<{ ak: string; client_id: string }>(`${API_BASE}/auth/me`)
    },
    listTasks() {
        return request<TranscodeTask[]>(`${API_BASE}/transcode/tasks`)
    },
    createTask(data: CreateTaskRequest) {
        return request<{ task_id: string }>(`${API_BASE}/transcode/tasks`, {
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
