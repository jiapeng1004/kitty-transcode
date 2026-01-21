import React, {useEffect, useState} from 'react'
import {
    Button,
    Card,
    Form,
    Input,
    InputNumber,
    Layout,
    message,
    Modal,
    Progress,
    Select,
    Space,
    Switch,
    Table,
    Tag,
    Typography,
} from 'antd'
import {
    ArrowDownOutlined,
    ArrowUpOutlined,
    DeleteOutlined,
    LogoutOutlined,
    PauseCircleOutlined,
    PlayCircleOutlined,
    PlusOutlined,
    ReloadOutlined,
    ThunderboltOutlined,
} from '@ant-design/icons'
import {api, TranscodeTask} from './api'

const {Header, Content} = Layout
const {Title, Text} = Typography

export const App: React.FC = () => {
    const [ak, setAk] = useState('')
    const [sk, setSk] = useState('')
    const [loading, setLoading] = useState(false)
    const [authed, setAuthed] = useState(false)
    const [tasks, setTasks] = useState<TranscodeTask[]>([])
    const [isCreateModalOpen, setIsCreateModalOpen] = useState(false)
    const [isDetailModalOpen, setIsDetailModalOpen] = useState(false)
    const [selectedTask, setSelectedTask] = useState<TranscodeTask | null>(null)
    const [autoRefresh, setAutoRefresh] = useState(true)
    const [refreshInterval, setRefreshInterval] = useState(5)
    const [searchText, setSearchText] = useState('')
    const [statusFilter, setStatusFilter] = useState<string | undefined>(undefined)
    const [form] = Form.useForm()

    useEffect(() => {
        api
            .me()
            .then(() => {
                setAuthed(true)
                refreshTasks()
            })
            .catch(() => {
                setAuthed(false)
            })
    }, [])

    useEffect(() => {
        if (!authed || !autoRefresh) return

        const interval = setInterval(() => {
            refreshTasks()
        }, refreshInterval * 1000)

        return () => clearInterval(interval)
    }, [authed, autoRefresh, refreshInterval])

    const refreshTasks = () => {
        setLoading(true)
        api
            .listTasks()
            .then(setTasks)
            .catch((e) => message.error(e.message))
            .finally(() => setLoading(false))
    }

    const handleLogin = async () => {
        setLoading(true)
        try {
            await api.login({ak, sk})
            setAuthed(true)
            message.success('登录成功')
            refreshTasks()
        } catch (e: any) {
            message.error(e.message || '登录失败')
            setAuthed(false)
        } finally {
            setLoading(false)
        }
    }

    const handleLogout = async () => {
        await api.logout()
        setAuthed(false)
        setTasks([])
        message.info('已退出登录')
    }

    const handleCreateTask = async (values: any) => {
        setLoading(true)
        try {
            await api.createTask({
                ...values,
                videoWidth: values.videoWidth ? Number(values.videoWidth) : undefined,
                videoHeight: values.videoHeight ? Number(values.videoHeight) : undefined,
                priority: values.priority ? Number(values.priority) : undefined,
            })
            message.success('任务创建成功')
            setIsCreateModalOpen(false)
            form.resetFields()
            refreshTasks()
        } catch (e: any) {
            message.error(e.message || '创建任务失败')
        } finally {
            setLoading(false)
        }
    }

    const updateTaskPriority = async (task: TranscodeTask, delta: number) => {
        const newPriority = task.priority + delta
        try {
            await api.updatePriority(task.id, newPriority)
            message.success('优先级更新成功')
            refreshTasks()
        } catch (e: any) {
            message.error(e.message)
        }
    }

    const handlePause = async (task: TranscodeTask) => {
        try {
            await api.pauseTask(task.id)
            message.info('任务已暂停')
            refreshTasks()
        } catch (e: any) {
            message.error(e.message)
        }
    }

    const handleResume = async (task: TranscodeTask) => {
        try {
            await api.resumeTask(task.id)
            message.success('任务已恢复')
            refreshTasks()
        } catch (e: any) {
            message.error(e.message)
        }
    }

    const handleDelete = async (task: TranscodeTask) => {
        Modal.confirm({
            title: '确认删除',
            content: `确认删除任务 ${task.id} ?`,
            okText: '确认',
            cancelText: '取消',
            onOk: async () => {
                try {
                    await api.deleteTask(task.id)
                    message.success('任务已删除')
                    refreshTasks()
                } catch (e: any) {
                    message.error(e.message)
                }
            },
        })
    }

    const handleForceRun = async (task: TranscodeTask) => {
        try {
            await api.forceRun(task.id)
            message.success('已强制开始执行')
            refreshTasks()
        } catch (e: any) {
            message.error(e.message)
        }
    }

    const handleViewDetail = (task: TranscodeTask) => {
        setSelectedTask(task)
        setIsDetailModalOpen(true)
    }

    const columns = [
        {
            title: 'ID',
            dataIndex: 'id',
            key: 'id',
            width: 100,
            ellipsis: true,
            render: (text: string) => <Text copyable={{text}}>{text.slice(-8)}</Text>,
        },
        {
            title: 'Source',
            dataIndex: 'source',
            key: 'source',
            ellipsis: true,
        },
        {
            title: '状态',
            dataIndex: 'status',
            key: 'status',
            render: (status: string) => {
                let color = 'default'
                if (status === 'completed') color = 'success'
                if (status === 'processing') color = 'processing'
                if (status === 'failed') color = 'error'
                if (status === 'queued') color = 'warning'
                return <Tag color={color}>{status.toUpperCase()}</Tag>
            },
        },
        {
            title: '进度',
            dataIndex: 'progress',
            key: 'progress',
            render: (progress: number) => (
                <Progress percent={parseFloat(progress.toFixed(1))} size="small"/>
            ),
        },
        {
            title: '优先级',
            dataIndex: 'priority',
            key: 'priority',
            width: 100,
            render: (priority: number, record: TranscodeTask) => (
                <Space>
                    {priority}
                    <Space.Compact>
                        <Button
                            size="small"
                            icon={<ArrowUpOutlined/>}
                            onClick={() => updateTaskPriority(record, 1)}
                        />
                        <Button
                            size="small"
                            icon={<ArrowDownOutlined/>}
                            onClick={() => updateTaskPriority(record, -1)}
                        />
                    </Space.Compact>
                </Space>
            ),
        },
        {
            title: '创建时间',
            dataIndex: 'createdAt',
            key: 'createdAt',
            render: (time: string) => new Date(time).toLocaleString(),
        },
        {
            title: '操作',
            key: 'actions',
            render: (_: any, record: TranscodeTask) => (
                <Space size="small">
                    <Button
                        size="small"
                        onClick={() => handleViewDetail(record)}
                    >
                        详情
                    </Button>
                    {record.paused ? (
                        <Button
                            type="primary"
                            size="small"
                            ghost
                            icon={<PlayCircleOutlined/>}
                            onClick={() => handleResume(record)}
                        >
                            恢复
                        </Button>
                    ) : (
                        <Button
                            size="small"
                            icon={<PauseCircleOutlined/>}
                            onClick={() => handlePause(record)}
                        >
                            暂停
                        </Button>
                    )}
                    <Button
                        size="small"
                        icon={<ThunderboltOutlined/>}
                        onClick={() => handleForceRun(record)}
                    >
                        强制
                    </Button>
                    <Button
                        danger
                        size="small"
                        icon={<DeleteOutlined/>}
                        onClick={() => handleDelete(record)}
                    >
                        删除
                    </Button>
                </Space>
            ),
        },
    ]

    if (!authed) {
        return (
            <div className="min-h-screen bg-gray-50 flex items-center justify-center p-4">
                <Card className="w-full max-w-md shadow-lg">
                    <div className="text-center mb-8">
                        <Title level={2}>AK/SK 登录</Title>
                        <Text type="secondary">欢迎访问视频转码统计系统</Text>
                    </div>
                    <Form layout="vertical" onFinish={handleLogin}>
                        <Form.Item label="AK" required>
                            <Input
                                placeholder="请输入 Access Key"
                                value={ak}
                                onChange={(e) => setAk(e.target.value)}
                            />
                        </Form.Item>
                        <Form.Item label="SK" required>
                            <Input.Password
                                placeholder="请输入 Secret Key"
                                value={sk}
                                onChange={(e) => setSk(e.target.value)}
                            />
                        </Form.Item>
                        <Form.Item>
                            <Button
                                type="primary"
                                htmlType="submit"
                                block
                                loading={loading}
                                size="large"
                            >
                                登录
                            </Button>
                        </Form.Item>
                    </Form>
                </Card>
            </div>
        )
    }

    return (
        <Layout className="min-h-screen">
            <Header className="bg-white px-4 md:px-8 flex items-center justify-between border-b shadow-sm">
                <Space align="center">
                    <div className="bg-blue-600 p-1.5 rounded mr-2">
                        <ThunderboltOutlined className="text-white text-xl"/>
                    </div>
                    <Title level={4} style={{margin: 0}}>
                        转码任务控制台
                    </Title>
                </Space>
                <Button icon={<LogoutOutlined/>} onClick={handleLogout}>
                    退出登录
                </Button>
            </Header>

            <Content className="p-4 md:p-8 max-w-7xl mx-auto w-full">
                <div className="mb-6 flex flex-wrap justify-between items-center gap-4">
                    <Space>
                        <Button
                            type="primary"
                            icon={<PlusOutlined/>}
                            size="large"
                            onClick={() => setIsCreateModalOpen(true)}
                        >
                            新建任务
                        </Button>
                        <Button
                            icon={<ReloadOutlined/>}
                            size="large"
                            onClick={refreshTasks}
                            loading={loading}
                        >
                            刷新列表
                        </Button>
                    </Space>
                    <Space>
                        <Text>自动刷新:</Text>
                        <Switch checked={autoRefresh} onChange={setAutoRefresh}/>
                        {autoRefresh && (
                            <InputNumber
                                min={1}
                                max={60}
                                value={refreshInterval}
                                onChange={(val) => setRefreshInterval(val || 5)}
                                addonAfter="秒"
                                style={{width: 120}}
                            />
                        )}
                    </Space>
                </div>

                <Card className="shadow-sm">
                    <div className="mb-4 flex flex-wrap gap-4">
                        <Input
                            placeholder="搜索任务ID或源地址"
                            value={searchText}
                            onChange={(e) => setSearchText(e.target.value)}
                            style={{width: 300}}
                            allowClear
                        />
                        <Select
                            placeholder="筛选状态"
                            value={statusFilter}
                            onChange={setStatusFilter}
                            style={{width: 150}}
                            allowClear
                        >
                            <Select.Option value="pending">PENDING</Select.Option>
                            <Select.Option value="running">RUNNING</Select.Option>
                            <Select.Option value="completed">COMPLETED</Select.Option>
                            <Select.Option value="failed">FAILED</Select.Option>
                            <Select.Option value="canceled">CANCELED</Select.Option>
                        </Select>
                    </div>
                    <Table
                        dataSource={tasks.filter(task => {
                            const matchSearch = !searchText ||
                                task.id.toLowerCase().includes(searchText.toLowerCase()) ||
                                task.source.toLowerCase().includes(searchText.toLowerCase())
                            const matchStatus = !statusFilter || task.status === statusFilter
                            return matchSearch && matchStatus
                        })}
                        columns={columns}
                        rowKey="id"
                        loading={loading}
                        pagination={{pageSize: 10}}
                        scroll={{x: 'max-content'}}
                    />
                </Card>

                <Modal
                    title="新建转码任务"
                    open={isCreateModalOpen}
                    onCancel={() => setIsCreateModalOpen(false)}
                    footer={null}
                    width={600}
                >
                    <Form
                        form={form}
                        layout="vertical"
                        onFinish={handleCreateTask}
                        initialValues={{priority: 0}}
                    >
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-4">
                            <Form.Item
                                name="source"
                                label="源地址 (URL 或共享路径)"
                                className="col-span-full"
                                rules={[{required: true, message: '请输入源地址'}]}
                            >
                                <Input placeholder="rtmp://... 或 /mnt/share/..."/>
                            </Form.Item>
                            <Form.Item
                                name="callbackUrl"
                                label="回调地址"
                                className="col-span-full"
                                rules={[{required: true, message: '请输入回调地址'}]}
                            >
                                <Input placeholder="http://api.example.com/callback"/>
                            </Form.Item>
                            <Form.Item name="outputPreset" label="输出预设">
                                <Input placeholder="如: h264_720p"/>
                            </Form.Item>
                            <Form.Item name="videoWidth" label="视频宽度">
                                <InputNumber className="w-full" placeholder="如: 1280"/>
                            </Form.Item>
                            <Form.Item name="videoHeight" label="视频高度">
                                <InputNumber className="w-full" placeholder="如: 720"/>
                            </Form.Item>
                            <Form.Item name="videoBitrate" label="视频码率">
                                <Input placeholder="如: 2000k"/>
                            </Form.Item>
                            <Form.Item name="audioBitrate" label="音频码率">
                                <Input placeholder="如: 128k"/>
                            </Form.Item>
                            <Form.Item name="priority" label="优先级">
                                <InputNumber className="w-full"/>
                            </Form.Item>
                        </div>
                        <Form.Item className="mb-0 flex justify-end">
                            <Space>
                                <Button onClick={() => setIsCreateModalOpen(false)}>取消</Button>
                                <Button type="primary" htmlType="submit" loading={loading}>
                                    提交
                                </Button>
                            </Space>
                        </Form.Item>
                    </Form>
                </Modal>

                <Modal
                    title="任务详情"
                    open={isDetailModalOpen}
                    onCancel={() => setIsDetailModalOpen(false)}
                    footer={[
                        <Button key="close" onClick={() => setIsDetailModalOpen(false)}>
                            关闭
                        </Button>,
                    ]}
                    width={700}
                >
                    {selectedTask && (
                        <div className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div>
                                    <Text type="secondary">任务 ID</Text>
                                    <div className="mt-1">
                                        <Text copyable={{text: selectedTask.id}}>
                                            {selectedTask.id}
                                        </Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">状态</Text>
                                    <div className="mt-1">
                                        <Tag color={
                                            selectedTask.status === 'completed' ? 'success' :
                                                selectedTask.status === 'processing' ? 'processing' :
                                                    selectedTask.status === 'failed' ? 'error' :
                                                        selectedTask.status === 'queued' ? 'warning' : 'default'
                                        }>
                                            {selectedTask.status.toUpperCase()}
                                        </Tag>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">源地址</Text>
                                    <div className="mt-1">
                                        <Text copyable={{text: selectedTask.source}}>
                                            {selectedTask.source}
                                        </Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">源类型</Text>
                                    <div className="mt-1">
                                        <Text>{selectedTask.sourceType}</Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">回调地址</Text>
                                    <div className="mt-1">
                                        <Text copyable={{text: selectedTask.callbackUrl}}>
                                            {selectedTask.callbackUrl}
                                        </Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">输出预设</Text>
                                    <div className="mt-1">
                                        <Text>{selectedTask.outputPreset || '-'}</Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">视频分辨率</Text>
                                    <div className="mt-1">
                                        <Text>
                                            {selectedTask.videoWidth && selectedTask.videoHeight
                                                ? `${selectedTask.videoWidth}x${selectedTask.videoHeight}`
                                                : '-'}
                                        </Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">优先级</Text>
                                    <div className="mt-1">
                                        <Text>{selectedTask.priority}</Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">视频码率</Text>
                                    <div className="mt-1">
                                        <Text>{selectedTask.videoBitrate || '-'}</Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">音频码率</Text>
                                    <div className="mt-1">
                                        <Text>{selectedTask.audioBitrate || '-'}</Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">创建时间</Text>
                                    <div className="mt-1">
                                        <Text>{new Date(selectedTask.createdAt).toLocaleString()}</Text>
                                    </div>
                                </div>
                                <div>
                                    <Text type="secondary">更新时间</Text>
                                    <div className="mt-1">
                                        <Text>{new Date(selectedTask.updatedAt).toLocaleString()}</Text>
                                    </div>
                                </div>
                            </div>
                            <div>
                                <Text type="secondary">进度</Text>
                                <div className="mt-2">
                                    <Progress
                                        percent={parseFloat(selectedTask.progress.toFixed(1))}
                                        status={
                                            selectedTask.status === 'failed' ? 'exception' :
                                                selectedTask.status === 'completed' ? 'success' : 'active'
                                        }
                                    />
                                </div>
                            </div>
                            {selectedTask.outputUrl && (
                                <div>
                                    <Text type="secondary">输出地址</Text>
                                    <div className="mt-1">
                                        <Text copyable={{text: selectedTask.outputUrl}}>
                                            {selectedTask.outputUrl}
                                        </Text>
                                    </div>
                                </div>
                            )}
                            {selectedTask.errorMessage && (
                                <div>
                                    <Text type="danger">错误信息</Text>
                                    <div className="mt-1 p-3 bg-red-50 rounded">
                                        <Text type="danger">{selectedTask.errorMessage}</Text>
                                    </div>
                                </div>
                            )}
                        </div>
                    )}
                </Modal>
            </Content>
        </Layout>
    )
}
