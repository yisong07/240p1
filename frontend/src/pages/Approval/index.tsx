import React, { useEffect, useState, useCallback } from 'react';
import {
  Table,
  Card,
  Tag,
  Space,
  Button,
  Modal,
  Input,
  message,
  Badge,
  Row,
  Col,
  Statistic,
  Divider,
  Select,
} from 'antd';
import { CheckOutlined, CloseOutlined, UndoOutlined } from '@ant-design/icons';
import { requestApi } from '@/services/api';
import { HeadcountRequest, RequestStatus } from '@/types';
import type { ColumnsType } from 'antd/es/table';

const { TextArea } = Input;
const { confirm } = Modal;

const ApprovalPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [requests, setRequests] = useState<HeadcountRequest[]>([]);
  const [filterStatus, setFilterStatus] = useState<string>('');
  const [selectedRequest, setSelectedRequest] = useState<HeadcountRequest | null>(null);
  const [approveModalVisible, setApproveModalVisible] = useState(false);
  const [rejectModalVisible, setRejectModalVisible] = useState(false);
  const [approvalComment, setApprovalComment] = useState('');
  const [processing, setProcessing] = useState(false);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await requestApi.getApprovalList({
        page: 1,
        page_size: 100,
        status: filterStatus || undefined,
      });
      if (res.code === 0) {
        setRequests(res.data.items);
      } else {
        message.error(res.message);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '获取审批列表失败');
    } finally {
      setLoading(false);
    }
  }, [filterStatus]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const getStatusTag = (status: RequestStatus) => {
    const statusMap: Record<RequestStatus, { color: string; text: string }> = {
      submitted: { color: 'processing', text: '待审批' },
      approved: { color: 'success', text: '已通过' },
      rejected: { color: 'error', text: '已驳回' },
      released: { color: 'default', text: '已释放' },
    };
    const info = statusMap[status] || { color: 'default', text: status };
    return <Tag color={info.color}>{info.text}</Tag>;
  };

  const handleApprove = (record: HeadcountRequest) => {
    setSelectedRequest(record);
    setApprovalComment('');
    setApproveModalVisible(true);
  };

  const handleReject = (record: HeadcountRequest) => {
    setSelectedRequest(record);
    setApprovalComment('');
    setRejectModalVisible(true);
  };

  const handleRelease = (record: HeadcountRequest) => {
    confirm({
      title: '确认释放编制',
      icon: <UndoOutlined />,
      content: `确定要释放申请单号 ${record.request_no} 的 ${record.expected_headcount} 个编制吗？释放后该编制将返还到部门剩余额度中。`,
      okText: '确认释放',
      okType: 'danger',
      cancelText: '取消',
      async onOk() {
        setProcessing(true);
        try {
          const res = await requestApi.release(record.id);
          if (res.code === 0) {
            message.success('编制已释放');
            fetchData();
          } else {
            message.error(res.message);
          }
        } catch (error: any) {
          message.error(error.response?.data?.message || '释放编制失败');
        } finally {
          setProcessing(false);
        }
      },
    });
  };

  const submitApprove = async () => {
    if (!selectedRequest) return;

    setProcessing(true);
    try {
      const res = await requestApi.approve(selectedRequest.id, approvalComment);
      if (res.code === 0) {
        message.success('审批通过');
        setApproveModalVisible(false);
        fetchData();
      } else {
        message.error(res.message);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '审批失败');
    } finally {
      setProcessing(false);
    }
  };

  const submitReject = async () => {
    if (!selectedRequest) return;

    if (!approvalComment.trim()) {
      message.error('请填写驳回原因');
      return;
    }

    setProcessing(true);
    try {
      const res = await requestApi.reject(selectedRequest.id, approvalComment);
      if (res.code === 0) {
        message.success('已驳回');
        setRejectModalVisible(false);
        fetchData();
      } else {
        message.error(res.message);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '操作失败');
    } finally {
      setProcessing(false);
    }
  };

  const columns: ColumnsType<HeadcountRequest> = [
    {
      title: '申请单号',
      dataIndex: 'request_no',
      key: 'request_no',
      fixed: 'left',
      width: 150,
    },
    {
      title: '申请人',
      dataIndex: ['requester', 'real_name'],
      key: 'requester_name',
      width: 100,
    },
    {
      title: '部门',
      dataIndex: ['department', 'name'],
      key: 'department_name',
    },
    {
      title: '岗位',
      dataIndex: ['position', 'name'],
      key: 'position_name',
    },
    {
      title: '招聘人数',
      dataIndex: 'expected_headcount',
      key: 'expected_headcount',
      width: 100,
      render: (v: number) => <span style={{ fontWeight: 'bold' }}>{v} 人</span>,
    },
    {
      title: '申请理由',
      dataIndex: 'reason',
      key: 'reason',
      ellipsis: true,
      width: 200,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: RequestStatus) => {
        if (status === 'submitted') {
          return <Badge status="processing" text={getStatusTag(status)} />;
        }
        return getStatusTag(status);
      },
    },
    {
      title: '申请时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 170,
      render: (v: string) => new Date(v).toLocaleString(),
    },
    {
      title: '审批意见',
      dataIndex: 'approval_comment',
      key: 'approval_comment',
      ellipsis: true,
      width: 150,
      render: (v: string) => v || '-',
    },
    {
      title: '操作',
      key: 'action',
      fixed: 'right',
      width: 200,
      render: (_: any, record: HeadcountRequest) => (
        <Space size="small">
          {record.status === 'submitted' && (
            <>
              <Button
                type="primary"
                size="small"
                icon={<CheckOutlined />}
                onClick={() => handleApprove(record)}
              >
                通过
              </Button>
              <Button
                danger
                size="small"
                icon={<CloseOutlined />}
                onClick={() => handleReject(record)}
              >
                驳回
              </Button>
            </>
          )}
          {record.status === 'approved' && (
            <Button
              size="small"
              icon={<UndoOutlined />}
              onClick={() => handleRelease(record)}
            >
              释放编制
            </Button>
          )}
        </Space>
      ),
    },
  ];

  const stats = {
    total: requests.length,
    submitted: requests.filter((r) => r.status === 'submitted').length,
    approved: requests.filter((r) => r.status === 'approved').length,
    rejected: requests.filter((r) => r.status === 'rejected').length,
  };

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>审批管理</h2>

      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Card size="small">
            <Statistic title="申请总数" value={stats.total} />
          </Card>
        </Col>
        <Col span={6}>
          <Card size="small">
            <Statistic
              title="待审批"
              value={stats.submitted}
              valueStyle={{ color: '#1890ff' }}
              prefix={stats.submitted > 0 ? <Badge count={stats.submitted} /> : null}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card size="small">
            <Statistic
              title="已通过"
              value={stats.approved}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card size="small">
            <Statistic
              title="已驳回"
              value={stats.rejected}
              valueStyle={{ color: '#ff4d4f' }}
            />
          </Card>
        </Col>
      </Row>

      <Card
        extra={
          <Space>
            <Button onClick={fetchData}>刷新</Button>
            <Select
              value={filterStatus}
              onChange={setFilterStatus}
              style={{ width: 140 }}
              placeholder="筛选状态"
              allowClear
              options={[
                { value: '', label: '全部' },
                { value: 'submitted', label: '待审批' },
                { value: 'approved', label: '已通过' },
                { value: 'rejected', label: '已驳回' },
                { value: 'released', label: '已释放' },
              ]}
            />
          </Space>
        }
      >
        <Table
          columns={columns}
          dataSource={requests}
          rowKey="id"
          loading={loading}
          scroll={{ x: 1400 }}
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total: number) => `共 ${total} 条记录`,
          }}
        />
      </Card>

      <Modal
        title="审批通过"
        open={approveModalVisible}
        onOk={submitApprove}
        onCancel={() => setApproveModalVisible(false)}
        confirmLoading={processing}
        okText="确认通过"
        okButtonProps={{ type: 'primary' }}
        cancelText="取消"
      >
        {selectedRequest && (
          <div>
            <p>
              <strong>申请单号:</strong> {selectedRequest.request_no}
            </p>
            <p>
              <strong>部门:</strong> {selectedRequest.department?.name}
            </p>
            <p>
              <strong>岗位:</strong> {selectedRequest.position?.name}
            </p>
            <p>
              <strong>招聘人数:</strong> {selectedRequest.expected_headcount} 人
            </p>
            <p>
              <strong>申请理由:</strong> {selectedRequest.reason}
            </p>
            <Divider />
            <p>
              <label style={{ display: 'block', marginBottom: 8 }}>审批意见（可选）:</label>
              <TextArea
                value={approvalComment}
                onChange={(e) => setApprovalComment(e.target.value)}
                rows={3}
                placeholder="请输入审批意见..."
              />
            </p>
          </div>
        )}
      </Modal>

      <Modal
        title="驳回申请"
        open={rejectModalVisible}
        onOk={submitReject}
        onCancel={() => setRejectModalVisible(false)}
        confirmLoading={processing}
        okText="确认驳回"
        okButtonProps={{ danger: true }}
        cancelText="取消"
      >
        {selectedRequest && (
          <div>
            <p>
              <strong>申请单号:</strong> {selectedRequest.request_no}
            </p>
            <p>
              <strong>部门:</strong> {selectedRequest.department?.name}
            </p>
            <p>
              <strong>岗位:</strong> {selectedRequest.position?.name}
            </p>
            <Divider />
            <p>
              <label style={{ display: 'block', marginBottom: 8, color: '#ff4d4f' }}>
                驳回原因（必填）:
              </label>
              <TextArea
                value={approvalComment}
                onChange={(e) => setApprovalComment(e.target.value)}
                rows={4}
                placeholder="请详细说明驳回原因..."
              />
            </p>
          </div>
        )}
      </Modal>
    </div>
  );
};

export default ApprovalPage;
