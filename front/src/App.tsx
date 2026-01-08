import React, { useEffect, useState } from 'react'
import {
    Layout,
    Form,
    Input,
    Button,
    Table,
    Tag,
    Progress,
    message,
    Space,
    Card,
    Typography,
    Modal,
    InputNumber,
} from 'antd'
import {
    LogoutOutlined,
    PlusOutlined,
    ReloadOutlined,
    PauseCircleOutlined,
    PlayCircleOutlined,
    DeleteOutlined,
    ThunderboltOutlined,
    ArrowUpOutlined,
    ArrowDownOutlined,
} from '@ant-design/icons'
import { api, TranscodeTask } from './api'

const { Header, Content } = Layout
const { Title, Text } = Typography

export const App: React.FC = () => {
    const [ak, setAk] = useState('')
    const [sk, setSk] = useState('')
    const [loading, setLoading] = useState(false)
    const [authed, setAuthed] = useState(false)
    const [tasks, setTasks] = useState<TranscodeTask[]>([])
    const [isCreateModalOpen, setIsCreateModalOpen] = useState(false)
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
            await api.login({ ak, sk })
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
                video_width: values.video_width ? Number(values.video_width) : undefined,
                video_height: values.video_height ? Number(values.video_height) : undefined,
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

    const columns = [
        {
            title: 'ID',
            dataIndex: 'id',
            key: 'id',
            width: 100,
            ellipsis: true,
            render: (text: string) => <Text copyable={{ text }}>{text.slice(-8)}</Text>,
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
                <Progress percent={parseFloat(progress.toFixed(1))} size="small" />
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
                            icon={<ArrowUpOutlined />}
                            onClick={() => updateTaskPriority(record, 1)}
                        />
                        <Button
                            size="small"
                            icon={<ArrowDownOutlined />}
                            onClick={() => updateTaskPriority(record, -1)}
                        />
                    </Space.Compact>
                </Space>
            ),
        },
        {
            title: '创建时间',
            dataIndex: 'created_at',
            key: 'created_at',
            render: (time: string) => new Date(time).toLocaleString(),
        },
        {
            title: '操作',
            key: 'actions',
            render: (_: any, record: TranscodeTask) => (
                <Space size="small">
                    {record.paused ? (
                        <Button
                            type="primary"
                            size="small"
                            ghost
                            icon={<PlayCircleOutlined />}
                            onClick={() => handleResume(record)}
                        >
                            恢复
                        </Button>
                    ) : (
                        <Button
                            size="small"
                            icon={<PauseCircleOutlined />}
                            onClick={() => handlePause(record)}
                        >
                            暂停
                        </Button>
                    )}
                    <Button
                        size="small"
                        icon={<ThunderboltOutlined />}
                        onClick={() => handleForceRun(record)}
                    >
                        强制
                    </Button>
                    <Button
                        danger
                        size="small"
                        icon={<DeleteOutlined />}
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
                        <ThunderboltOutlined className="text-white text-xl" />
                    </div>
                    <Title level={4} style={{ margin: 0 }}>
                        转码任务控制台
                    </Title>
                </Space>
                <Button icon={<LogoutOutlined />} onClick={handleLogout}>
                    退出登录
                </Button>
            </Header>

            <Content className="p-4 md:p-8 max-w-7xl mx-auto w-full">
                <div className="mb-6 flex flex-wrap justify-between items-center gap-4">
                    <Space>
                        <Button
                            type="primary"
                            icon={<PlusOutlined />}
                            size="large"
                            onClick={() => setIsCreateModalOpen(true)}
                        >
                            新建任务
                        </Button>
                        <Button
                            icon={<ReloadOutlined />}
                            size="large"
                            onClick={refreshTasks}
                            loading={loading}
                        >
                            刷新列表
                        </Button>
                    </Space>
                </div>

                <Card className="shadow-sm">
                    <Table
                        dataSource={tasks}
                        columns={columns}
                        rowKey="id"
                        loading={loading}
                        pagination={{ pageSize: 10 }}
                        scroll={{ x: 'max-content' }}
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
                        initialValues={{ priority: 0 }}
                    >
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-4">
                            <Form.Item
                                name="source"
                                label="源地址 (URL 或共享路径)"
                                className="col-span-full"
                                rules={[{ required: true, message: '请输入源地址' }]}
                            >
                                <Input placeholder="rtmp://... 或 /mnt/share/..." />
                            </Form.Item>
                            <Form.Item
                                name="callback_url"
                                label="回调地址"
                                className="col-span-full"
                                rules={[{ required: true, message: '请输入回调地址' }]}
                            >
                                <Input placeholder="http://api.example.com/callback" />
                            </Form.Item>
                            <Form.Item name="output_preset" label="输出预设">
                                <Input placeholder="如: h264_720p" />
                            </Form.Item>
                            <Form.Item name="video_width" label="视频宽度">
                                <InputNumber className="w-full" placeholder="如: 1280" />
                            </Form.Item>
                            <Form.Item name="video_height" label="视频高度">
                                <InputNumber className="w-full" placeholder="如: 720" />
                            </Form.Item>
                            <Form.Item name="video_bitrate" label="视频码率">
                                <Input placeholder="如: 2000k" />
                            </Form.Item>
                            <Form.Item name="audio_bitrate" label="音频码率">
                                <Input placeholder="如: 128k" />
                            </Form.Item>
                            <Form.Item name="priority" label="优先级">
                                <InputNumber className="w-full" />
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
            </Content>
        </Layout>
    )
}
