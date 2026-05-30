import React, { useEffect, useState, useCallback } from 'react';
import { Card, Row, Col, Statistic, Select, Spin, message, Table, Tag } from 'antd';
import { TeamOutlined, UserOutlined, UserAddOutlined } from '@ant-design/icons';
import ReactECharts from 'echarts-for-react';
import { headcountApi } from '@/services/api';
import { HeadcountSummary } from '@/types';

const DashboardPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [summary, setSummary] = useState<HeadcountSummary[]>([]);
  const [year, setYear] = useState(new Date().getFullYear());

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await headcountApi.getSummary(year);
      if (res.code === 0) {
        setSummary(res.data ?? []);
      } else {
        message.error(res.message);
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '获取数据失败');
    } finally {
      setLoading(false);
    }
  }, [year]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const totalTotal = summary.reduce((sum, item) => sum + item.total_count, 0);
  const totalUsed = summary.reduce((sum, item) => sum + item.used_count, 0);
  const totalRemaining = summary.reduce((sum, item) => sum + item.remaining_count, 0);

  const getChartOption = () => {
    const data = summary.map((item) => ({
      name: item.department_name,
      used: item.used_count,
      remaining: item.remaining_count,
    }));

    return {
      tooltip: {
        trigger: 'axis',
        axisPointer: {
          type: 'shadow',
        },
      },
      legend: {
        data: ['已使用', '剩余'],
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
      },
      xAxis: {
        type: 'category',
        data: data.map((item) => item.name),
      },
      yAxis: {
        type: 'value',
        name: '人数',
      },
      series: [
        {
          name: '已使用',
          type: 'bar',
          stack: 'total',
          label: {
            show: true,
          },
          data: data.map((item) => item.used),
          itemStyle: {
            color: '#52c41a',
          },
        },
        {
          name: '剩余',
          type: 'bar',
          stack: 'total',
          label: {
            show: true,
          },
          data: data.map((item) => item.remaining),
          itemStyle: {
            color: '#1890ff',
          },
        },
      ],
    };
  };

  const getUtilizationOption = () => {
    const data = summary.map((item) => ({
      name: item.department_name,
      value: parseFloat(item.utilization),
    }));

    return {
      tooltip: {
        trigger: 'axis',
        formatter: '{b}: {c}%',
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
      },
      xAxis: {
        type: 'category',
        data: data.map((item) => item.name),
      },
      yAxis: {
        type: 'value',
        name: '使用率(%)',
        max: 100,
      },
      series: [
        {
          name: '使用率',
          type: 'bar',
          data: data.map((item) => item.value),
          itemStyle: {
            color: (params: any) => {
              if (params.data >= 80) return '#ff4d4f';
              if (params.data >= 60) return '#faad14';
              return '#52c41a';
            },
          },
          label: {
            show: true,
            position: 'top',
            formatter: '{c}%',
          },
        },
      ],
    };
  };

  const columns = [
    {
      title: '部门',
      dataIndex: 'department_name',
      key: 'department_name',
    },
    {
      title: '总编制',
      dataIndex: 'total_count',
      key: 'total_count',
      render: (v: number) => <span style={{ fontWeight: 'bold' }}>{v}</span>,
    },
    {
      title: '已使用',
      dataIndex: 'used_count',
      key: 'used_count',
    },
    {
      title: '剩余',
      dataIndex: 'remaining_count',
      key: 'remaining_count',
      render: (v: number, _record: HeadcountSummary) => (
        <Tag color={v === 0 ? 'red' : 'blue'}>
          {v === 0 ? '已满编' : v}
        </Tag>
      ),
    },
    {
      title: '使用率',
      dataIndex: 'utilization',
      key: 'utilization',
      render: (v: string, _record: HeadcountSummary) => {
        const rate = parseFloat(v);
        let color = 'green';
        if (rate >= 80) color = 'red';
        else if (rate >= 60) color = 'gold';
        return <Tag color={color}>{v}</Tag>;
      },
    },
  ];

  return (
    <div>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <h2 style={{ margin: 0 }}>编制驾驶舱</h2>
            <Select
              value={year}
              onChange={setYear}
              style={{ width: 120 }}
              options={[
                { value: new Date().getFullYear(), label: `${new Date().getFullYear()}年` },
                { value: new Date().getFullYear() - 1, label: `${new Date().getFullYear() - 1}年` },
              ]}
            />
          </div>
        </Col>
      </Row>

      <Spin spinning={loading}>
        <Row gutter={16} style={{ marginBottom: 24 }}>
          <Col span={8}>
            <Card>
              <Statistic
                title="总编制数"
                value={totalTotal}
                prefix={<TeamOutlined />}
                valueStyle={{ color: '#1890ff' }}
              />
            </Card>
          </Col>
          <Col span={8}>
            <Card>
              <Statistic
                title="已使用"
                value={totalUsed}
                prefix={<UserOutlined />}
                valueStyle={{ color: '#52c41a' }}
              />
            </Card>
          </Col>
          <Col span={8}>
            <Card>
              <Statistic
                title="剩余编制"
                value={totalRemaining}
                prefix={<UserAddOutlined />}
                valueStyle={{ color: totalRemaining > 0 ? '#faad14' : '#ff4d4f' }}
              />
            </Card>
          </Col>
        </Row>

        <Row gutter={16} style={{ marginBottom: 24 }}>
          <Col span={12}>
            <Card title="编制使用分布">
              {summary.length > 0 ? (
                <ReactECharts option={getChartOption()} style={{ height: 350 }} />
              ) : (
                <div style={{ textAlign: 'center', padding: 40, color: '#999' }}>
                  暂无数据
                </div>
              )}
            </Card>
          </Col>
          <Col span={12}>
            <Card title="各部门使用率">
              {summary.length > 0 ? (
                <ReactECharts option={getUtilizationOption()} style={{ height: 350 }} />
              ) : (
                <div style={{ textAlign: 'center', padding: 40, color: '#999' }}>
                  暂无数据
                </div>
              )}
            </Card>
          </Col>
        </Row>

        <Card title="部门编制详情">
          <Table
            columns={columns}
            dataSource={summary}
            rowKey="department_id"
            pagination={false}
          />
        </Card>
      </Spin>
    </div>
  );
};

export default DashboardPage;
