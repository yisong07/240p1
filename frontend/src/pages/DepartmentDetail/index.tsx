import React, { useEffect, useState, useCallback } from 'react';
import { Card, Row, Col, Statistic, Table, message, Spin, Select, Tag, Space, Divider } from 'antd';
import { TeamOutlined, UserOutlined, UserAddOutlined } from '@ant-design/icons';
import { departmentApi, headcountApi } from '@/services/api';
import { Department, HeadcountBudget, Position } from '@/types';

const DepartmentDetailPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [departments, setDepartments] = useState<Department[]>([]);
  const [selectedDeptId, setSelectedDeptId] = useState<number | null>(null);
  const [budget, setBudget] = useState<HeadcountBudget | null>(null);
  const [positions, setPositions] = useState<Position[]>([]);
  const [year, setYear] = useState(new Date().getFullYear());

  const fetchDepartments = useCallback(async () => {
    try {
      const res = await departmentApi.list();
      if (res.code === 0) {
        const departments = res.data ?? [];
        setDepartments(departments);
        if (departments.length > 0) {
          setSelectedDeptId(departments[0].id);
        }
      } else {
        message.error(res.message);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '获取部门列表失败');
    }
  }, []);

  const fetchDetail = useCallback(async () => {
    if (!selectedDeptId) return;

    setLoading(true);
    try {
      const [budgetRes, positionsRes] = await Promise.all([
        headcountApi.getDepartmentDetail(selectedDeptId, year),
        headcountApi.getPositionsByDepartment(selectedDeptId),
      ]);

      if (budgetRes.code === 0) {
        setBudget(budgetRes.data);
      } else {
        message.error(budgetRes.message);
      }

      if (positionsRes.code === 0) {
        setPositions(positionsRes.data ?? []);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '获取详情失败');
    } finally {
      setLoading(false);
    }
  }, [selectedDeptId, year]);

  useEffect(() => {
    fetchDepartments();
  }, [fetchDepartments]);

  useEffect(() => {
    fetchDetail();
  }, [fetchDetail]);

  const columns = [
    {
      title: '岗位编码',
      dataIndex: 'code',
      key: 'code',
    },
    {
      title: '岗位名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '职级',
      dataIndex: 'level',
      key: 'level',
      render: (v: string) => <Tag color="blue">{v}</Tag>,
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
  ];

  const selectedDept = departments.find((d) => d.id === selectedDeptId);

  return (
    <div>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={12}>
          <h2 style={{ margin: 0 }}>部门编制详情</h2>
        </Col>
        <Col span={12} style={{ textAlign: 'right' }}>
          <Space>
            <Select
              value={year}
              onChange={setYear}
              style={{ width: 120 }}
              options={[
                { value: new Date().getFullYear(), label: `${new Date().getFullYear()}年` },
                { value: new Date().getFullYear() - 1, label: `${new Date().getFullYear() - 1}年` },
              ]}
            />
            <Select
              value={selectedDeptId}
              onChange={setSelectedDeptId}
              style={{ width: 200 }}
              placeholder="请选择部门"
              options={departments.map((d) => ({
                value: d.id,
                label: `${d.code} - ${d.name}`,
              }))}
            />
          </Space>
        </Col>
      </Row>

      <Spin spinning={loading}>
        {budget && (
          <>
            <Row gutter={16} style={{ marginBottom: 24 }}>
              <Col span={24}>
                <Card title={`${selectedDept?.name} - 编制概况`} size="small">
                  <Row gutter={24}>
                    <Col span={6}>
                      <Statistic
                        title="部门编码"
                        value={selectedDept?.code || '-'}
                        prefix={<TeamOutlined />}
                      />
                    </Col>
                    <Col span={6}>
                      <Statistic
                        title="总编制"
                        value={budget.total_count}
                        prefix={<TeamOutlined />}
                        valueStyle={{ color: '#1890ff' }}
                      />
                    </Col>
                    <Col span={6}>
                      <Statistic
                        title="已使用"
                        value={budget.used_count}
                        prefix={<UserOutlined />}
                        valueStyle={{ color: '#52c41a' }}
                      />
                    </Col>
                    <Col span={6}>
                      <Statistic
                        title="剩余编制"
                        value={budget.remaining_count}
                        prefix={<UserAddOutlined />}
                        valueStyle={{
                          color: budget.remaining_count > 0 ? '#faad14' : '#ff4d4f',
                        }}
                      />
                    </Col>
                  </Row>
                </Card>
              </Col>
            </Row>

            <Divider />

            <Card title="编制使用率说明">
              <Row gutter={24}>
                <Col span={8}>
                  <Space>
                    <Tag color="green">正常</Tag>
                    <span style={{ color: '#888' }}>使用率 {'<'} 60%</span>
                  </Space>
                </Col>
                <Col span={8}>
                  <Space>
                    <Tag color="gold">预警</Tag>
                    <span style={{ color: '#888' }}>60% ≤ 使用率 {'<'} 80%</span>
                  </Space>
                </Col>
                <Col span={8}>
                  <Space>
                    <Tag color="red">紧张</Tag>
                    <span style={{ color: '#888' }}>使用率 ≥ 80%</span>
                  </Space>
                </Col>
              </Row>
              <Row style={{ marginTop: 16 }}>
                <Col span={24}>
                  <p style={{ color: '#666', margin: 0 }}>
                    当前部门使用率:{' '}
                    <strong>
                      {budget.total_count > 0
                        ? ((budget.used_count / budget.total_count) * 100).toFixed(2)
                        : 0}
                      %
                    </strong>
                  </p>
                </Col>
              </Row>
            </Card>

            <Divider />

            <Card title="岗位列表">
              <Table
                columns={columns}
                dataSource={positions}
                rowKey="id"
                pagination={false}
                locale={{
                  emptyText: '该部门暂无岗位',
                }}
              />
            </Card>
          </>
        )}

        {!budget && !loading && (
          <div style={{ textAlign: 'center', padding: 40, color: '#999' }}>
            暂无该部门的编制信息
          </div>
        )}
      </Spin>
    </div>
  );
};

export default DepartmentDetailPage;
