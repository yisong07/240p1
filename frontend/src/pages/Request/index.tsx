import React, { useEffect, useState, useCallback } from 'react';
import {
  Form,
  Select,
  InputNumber,
  Input,
  Button,
  Card,
  Row,
  Col,
  message,
  Spin,
  Alert,
  Statistic,
  Divider,
  Table,
  Tag,
  Modal,
} from 'antd';
import { TeamOutlined, UserAddOutlined, ExclamationCircleOutlined } from '@ant-design/icons';
import { departmentApi, headcountApi, requestApi } from '@/services/api';
import { useAuthStore } from '@/store/auth';
import { Department, HeadcountBudget, Position, HeadcountRequest, RequestStatus } from '@/types';
import type { ColumnsType } from 'antd/es/table';

const { TextArea } = Input;
const { confirm } = Modal;

const RequestPage: React.FC = () => {
  const [form] = Form.useForm();
  const { isHRD } = useAuthStore();
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [departments, setDepartments] = useState<Department[]>([]);
  const [positions, setPositions] = useState<Position[]>([]);
  const [budget, setBudget] = useState<HeadcountBudget | null>(null);
  const [myRequests, setMyRequests] = useState<HeadcountRequest[]>([]);
  const [selectedDeptId, setSelectedDeptId] = useState<number | null>(null);

  const fetchDepartments = useCallback(async () => {
    setLoading(true);
    try {
      const res = await departmentApi.list();
      if (res.code === 0) {
        setDepartments(res.data);
      } else {
        message.error(res.message);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '获取部门列表失败');
    } finally {
      setLoading(false);
    }
  }, []);

  const fetchPositions = useCallback(async (deptId: number) => {
    try {
      const [positionsRes, budgetRes] = await Promise.all([
        headcountApi.getPositionsByDepartment(deptId),
        headcountApi.getDepartmentDetail(deptId),
      ]);

      if (positionsRes.code === 0) {
        setPositions(positionsRes.data);
      }

      if (budgetRes.code === 0) {
        setBudget(budgetRes.data);
      } else {
        setBudget(null);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '获取岗位列表失败');
    }
  }, []);

  const fetchMyRequests = useCallback(async () => {
    try {
      const res = await requestApi.getMyRequests({
        page: 1,
        page_size: 50,
      });
      if (res.code === 0) {
        setMyRequests(res.data.items);
      }
    } catch (error: any) {
      console.error('获取申请列表失败:', error);
    }
  }, []);

  useEffect(() => {
    fetchDepartments();
    fetchMyRequests();
  }, [fetchDepartments, fetchMyRequests]);

  const handleDeptChange = (deptId: number) => {
    setSelectedDeptId(deptId);
    form.setFieldValue('position_id', undefined);
    form.setFieldValue('expected_headcount', 1);
    fetchPositions(deptId);
  };

  const onFinish = async (values: any) => {
    if (!budget || budget.remaining_count < values.expected_headcount) {
      message.error('剩余编制不足，无法提交申请');
      return;
    }

    confirm({
      title: '确认提交申请',
      icon: <ExclamationCircleOutlined />,
      content: `申请招聘 ${values.expected_headcount} 人，该部门剩余编制 ${budget?.remaining_count || 0} 人。确定要提交吗？`,
      onOk: async () => {
        setSubmitting(true);
        try {
          const res = await requestApi.create({
            department_id: values.department_id,
            position_id: values.position_id,
            reason: values.reason,
            expected_headcount: values.expected_headcount,
          });
          if (res.code === 0) {
            message.success('申请提交成功');
            form.resetFields();
            setPositions([]);
            setBudget(null);
            setSelectedDeptId(null);
            fetchMyRequests();
            if (selectedDeptId) {
              fetchPositions(selectedDeptId);
            }
          } else {
            message.error(res.message);
          }
        } catch (error: any) {
          message.error(error.response?.data?.message || '提交申请失败');
        } finally {
          setSubmitting(false);
        }
      },
    });
  };

  const getStatusTag = (status: RequestStatus) => {
    const statusMap: Record<RequestStatus, { color: string; text: string }> = {
      submitted: { color: 'orange', text: '待审批' },
      approved: { color: 'green', text: '已通过' },
      rejected: { color: 'red', text: '已驳回' },
      released: { color: 'default', text: '已释放' },
    };
    const info = statusMap[status] || { color: 'default', text: status };
    return <Tag color={info.color}>{info.text}</Tag>;
  };

  const columns: ColumnsType<HeadcountRequest> = [
    {
      title: '申请单号',
      dataIndex: 'request_no',
      key: 'request_no',
      width: 150,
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
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: getStatusTag,
    },
    {
      title: '申请时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => new Date(v).toLocaleString(),
    },
    {
      title: '审批意见',
      dataIndex: 'approval_comment',
      key: 'approval_comment',
      ellipsis: true,
      render: (v: string) => v || '-',
    },
  ];

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>招聘占编申请</h2>

      <Row gutter={24}>
        <Col span={14}>
          <Card title="填写申请">
            <Spin spinning={loading}>
              <Form
                form={form}
                layout="vertical"
                onFinish={onFinish}
                initialValues={{ expected_headcount: 1 }}
              >
                <Form.Item
                  name="department_id"
                  label="申请部门"
                  rules={[{ required: true, message: '请选择部门' }]}
                >
                  <Select
                    placeholder="请选择申请部门"
                    onChange={handleDeptChange}
                    showSearch
                    optionFilterProp="children"
                  >
                    {departments.map((dept) => (
                      <Select.Option key={dept.id} value={dept.id}>
                        {dept.code} - {dept.name}
                      </Select.Option>
                    ))}
                  </Select>
                </Form.Item>

                {budget && (
                  <Alert
                    message={
                      <Row gutter={16}>
                        <Col span={8}>
                          <Statistic
                            title="总编制"
                            value={budget.total_count}
                            prefix={<TeamOutlined />}
                          />
                        </Col>
                        <Col span={8}>
                          <Statistic
                            title="已使用"
                            value={budget.used_count}
                            valueStyle={{ color: '#52c41a' }}
                          />
                        </Col>
                        <Col span={8}>
                          <Statistic
                            title="剩余"
                            value={budget.remaining_count}
                            valueStyle={{
                              color: budget.remaining_count > 0 ? '#faad14' : '#ff4d4f',
                            }}
                          />
                        </Col>
                      </Row>
                    }
                    type={budget.remaining_count > 0 ? 'info' : 'warning'}
                    showIcon
                  />
                )}

                <Divider style={{ margin: '16px 0' }} />

                <Form.Item
                  name="position_id"
                  label="申请岗位"
                  rules={[{ required: true, message: '请选择岗位' }]}
                >
                  <Select
                    placeholder="请先选择部门"
                    disabled={!selectedDeptId}
                    showSearch
                    optionFilterProp="children"
                  >
                    {positions.map((pos) => (
                      <Select.Option key={pos.id} value={pos.id}>
                        {pos.code} - {pos.name} ({pos.level})
                      </Select.Option>
                    ))}
                  </Select>
                </Form.Item>

                <Form.Item
                  name="expected_headcount"
                  label="招聘人数"
                  rules={[
                    { required: true, message: '请输入招聘人数' },
                    { type: 'number', min: 1, message: '招聘人数必须大于0' },
                  ]}
                >
                  <InputNumber
                    min={1}
                    max={budget?.remaining_count || 99}
                    style={{ width: '100%' }}
                    placeholder="请输入招聘人数"
                  />
                </Form.Item>

                <Form.Item
                  name="reason"
                  label="申请理由"
                  rules={[{ required: true, message: '请填写申请理由' }]}
                >
                  <TextArea
                    rows={4}
                    placeholder="请详细描述招聘需求原因、工作职责等..."
                    maxLength={500}
                    showCount
                  />
                </Form.Item>

                <Form.Item style={{ marginBottom: 0 }}>
                  <Button
                    type="primary"
                    htmlType="submit"
                    loading={submitting}
                    size="large"
                    icon={<UserAddOutlined />}
                    disabled={!budget || budget.remaining_count <= 0}
                  >
                    提交申请
                  </Button>
                </Form.Item>
              </Form>
            </Spin>
          </Card>
        </Col>

        <Col span={10}>
          <Card
            title="我的申请记录"
            extra={
              <Button type="link" onClick={fetchMyRequests} size="small">
                刷新
              </Button>
            }
          >
            <Table
              columns={columns}
              dataSource={myRequests}
              rowKey="id"
              pagination={false}
              size="small"
              scroll={{ y: 400 }}
              locale={{
                emptyText: '暂无申请记录',
              }}
            />
          </Card>

          {isHRD && (
            <Card title="审批说明" type="inner" style={{ marginTop: 16 }}>
              <Alert
                message="HRD 权限说明"
                description="作为 HRD，您可以在「审批管理」菜单中查看和审批所有占编申请。审批通过时系统会自动校验剩余编制，防止超编。"
                type="info"
                showIcon
              />
            </Card>
          )}
        </Col>
      </Row>
    </div>
  );
};

export default RequestPage;
