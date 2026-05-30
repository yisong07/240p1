# 人力编制与招聘预算驾驶舱 MVP

面向物流企业 HRBP 申请招聘占编、HRD 查看编制水位的轻量级管理系统。

## 技术栈

### 前端
- React 18 + TypeScript
- Vite 5
- Ant Design 5
- ECharts
- Axios
- Zustand (状态管理)

### 后端
- Go 1.22
- Echo (Web框架)
- GORM (ORM)
- PostgreSQL 15
- JWT 认证

### 基础设施
- Docker
- Nginx

## 功能模块

### 页面 (4个)
1. **登录页** - HRBP/HRD 账号登录
2. **编制驾驶舱** - 编制总览、部门使用分布、使用率图表
3. **部门编制详情** - 各部门编制详情、岗位列表
4. **招聘占编申请** - 提交占编申请、查看申请记录
5. **审批管理** (HRD专属) - 审批列表、通过/驳回、释放编制

### API 接口 (11个)
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| POST | /api/login | 登录 | 公开 |
| GET | /api/departments | 部门列表 | 登录 |
| GET | /api/headcount/summary | 编制汇总 | 登录 |
| GET | /api/headcount/departments/:id | 部门编制详情 | 登录 |
| POST | /api/headcount/requests | 提交占编申请 | HRBP/HRD |
| GET | /api/headcount/requests/my | 我的申请 | HRBP/HRD |
| GET | /api/headcount/requests | 审批列表 | HRD |
| POST | /api/headcount/requests/:id/approve | 审批通过 | HRD |
| POST | /api/headcount/requests/:id/reject | 审批驳回 | HRD |
| POST | /api/headcount/requests/:id/release | 占编释放 | HRD |
| GET | /api/audit-logs | 审计日志 | 登录 |

### 数据表 (6张)
1. `users` - 用户表 (HRBP/HRD账号)
2. `departments` - 部门表
3. `positions` - 岗位表
4. `headcount_budgets` - 编制预算表
5. `headcount_requests` - 占编申请表
6. `audit_logs` - 审计日志表

### 企业级特征
1. **防超编事务** - 审批通过时在数据库事务内校验 `remaining_count`，防止剩余不足。
2. **审批状态机** - 状态流转：submitted → approved/rejected；approved → released

## 快速开始

### 环境要求
- Docker

### 启动服务

```bash
# 构建镜像
docker build -t react-go-mvp .

# 运行容器 (宿主机端口: 18194)
docker run -d -p 18194:80 --name docker-question-194 react-go-mvp
```

### 访问地址
- **前端**: http://127.0.0.1:18194
- **后端 API**: http://127.0.0.1:18194/api (通过 Nginx 代理)

### 默认账号
| 角色 | 用户名 | 密码 |
|------|--------|------|
| HRD | hrd_zhang | hrd123 |
| HRBP | hrbp_li | hrbp123 |

### Seed 数据
系统启动时会自动创建以下基础数据：

**部门**:
- 总部 (HQ)
- 人力资源部 (HR)
- 运营部 (OP)
- 华东运营中心 (OP_E)
- 华南运营中心 (OP_S)

**岗位**:
- HRBP、人力资源经理、运营经理、运营主管、司机、仓管员

**编制预算 (2025年)**:
- 人力资源部: 总8 / 已用3 / 剩余5
- 运营部: 总20 / 已用12 / 剩余8
- 华东运营中心: 总50 / 已用35 / 剩余15
- 华南运营中心: 总30 / 已用20 / 剩余10

## 验收步骤

### 步骤 1: HRBP 查看某部门剩余编制
1. 使用 HRBP 账号登录: `hrbp_li` / `hrbp123`
2. 进入「编制驾驶舱」页面，查看各部门剩余编制
3. 或进入「部门编制详情」，选择特定部门查看详细信息

### 步骤 2: 提交占编申请
1. 进入「占编申请」页面
2. 选择部门（如：华东运营中心，剩余15人）
3. 选择岗位（如：司机）
4. 填写招聘人数（如：3人）
5. 填写申请理由
6. 点击「提交申请」

### 步骤 3: HRD 审批通过后剩余额度减少
1. 退出登录，使用 HRD 账号登录: `hrd_zhang` / `hrd123`
2. 进入「审批管理」页面
3. 找到刚提交的申请，状态为「待审批」
4. 点击「通过」，填写审批意见（可选）
5. 确认通过

**验证**:
- 该申请状态变为「已通过」
- 进入「编制驾驶舱」，该部门剩余编制减少相应数量
- 华东运营中心: 剩余15 → 12

### 步骤 4: 再提交超过剩余额度的申请被拒绝
1. 切换回 HRBP 账号
2. 再次进入「占编申请」页面
3. 选择同一部门（华东运营中心，剩余12人）
4. 填写招聘人数 **20人**（超过剩余12）
5. 提交申请

**验证**:
- 系统提示「剩余编制不足」
- 申请无法提交

### 步骤 5: 驾驶舱图表显示使用率变化
1. 进入「编制驾驶舱」页面
2. 观察「编制使用分布」柱状图和「各部门使用率」图表
3. 查看华东运营中心的使用率变化
   - 审批前: 35/50 = 70%
   - 审批后: 38/50 = 76%

## 并发验证说明

### 防超编机制
系统在审批通过时使用数据库事务保证数据一致性：

```go
// 核心事务逻辑
func (s *HeadcountRequestService) Approve(id uint, approverID uint, req ApproveRequest) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // 1. 查询申请
        var request model.HeadcountRequest
        if err := tx.First(&request, id).Error; err != nil {
            return errors.New("申请不存在")
        }

        // 2. 查询编制预算 (FOR UPDATE 行锁，防止并发修改)
        var budget model.HeadcountBudget
        err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
            Where("department_id = ? AND year = ?", request.DepartmentID, time.Now().Year()).
            First(&budget).Error
        
        // 3. 校验剩余编制
        if budget.RemainingCount < request.ExpectedHeadcount {
            return errors.New("剩余编制不足")
        }

        // 4. 更新申请状态
        request.Status = model.RequestStatusApproved
        request.ApproverID = &approverID
        tx.Save(&request)

        // 5. 扣减编制
        budget.UsedCount += request.ExpectedHeadcount
        tx.Save(&budget)

        // 6. 记录审计日志
        tx.Create(&auditLog)

        return nil
    })
}
```

### 并发测试说明
在高并发场景下（如多个HRD同时审批同一部门的申请）：

1. 第一个事务获得行锁，其他事务等待
2. 第一个事务扣减编制后提交，释放锁
3. 第二个事务获取锁，重新读取最新的 `RemainingCount`
4. 如果剩余不足，回滚并返回错误

**测试方法**:
```bash
# 可使用 Apache Bench (ab) 或 curl 模拟并发
# 注意：需要先获取有效的 JWT token
```

## 接口示例

### 登录
```bash
curl -X POST http://127.0.0.1:18194/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"hrbp_li","password":"hrbp123"}'
```

**响应**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user_info": {
      "id": 2,
      "username": "hrbp_li",
      "real_name": "李HRBP",
      "role": "hrbp"
    }
  }
}
```

### 获取编制汇总
```bash
curl http://127.0.0.1:18194/api/headcount/summary \
  -H "Authorization: Bearer <your-token>"
```

### 提交占编申请
```bash
curl -X POST http://127.0.0.1:18194/api/headcount/requests \
  -H "Authorization: Bearer <your-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "department_id": 4,
    "position_id": 5,
    "reason": "业务扩张，华东区需要增加3名司机",
    "expected_headcount": 3
  }'
```

### 审批通过
```bash
curl -X POST http://127.0.0.1:18194/api/headcount/requests/1/approve \
  -H "Authorization: Bearer <hrd-token>" \
  -H "Content-Type: application/json" \
  -d '{"comment":"业务需求合理，同意"}'
```

## 项目结构
```
react-go-mvp/
├── Dockerfile                 # 单文件 Docker 入口
├── .dockerignore              # Docker 忽略文件
├── backend/                   # Go 后端
│   ├── cmd/api/
│   │   └── main.go            # 入口
│   ├── internal/
│   │   ├── config/            # 配置
│   │   ├── database/          # 数据库连接
│   │   ├── handler/           # HTTP 处理器
│   │   ├── middleware/        # 中间件
│   │   ├── model/             # 数据模型
│   │   ├── pkg/               # 工具包 (jwt, response)
│   │   ├── router/            # 路由配置
│   │   └── service/           # 业务逻辑
│   ├── go.mod
│   └── Dockerfile
├── frontend/                   # React 前端
│   ├── src/
│   │   ├── components/        # 组件
│   │   ├── pages/             # 页面
│   │   ├── services/          # API 服务
│   │   ├── store/             # 状态管理
│   │   ├── types/             # TypeScript 类型
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   ├── nginx.conf
│   └── Dockerfile
├── database/init/              # 数据库初始化脚本
│   └── 01_schema.sql
└── README.md
```

## 停止服务
```bash
# 停止并删除容器
docker rm -f docker-question-194
```

## 常见问题

### 1. 前端无法连接后端
- 确保容器正在运行: `docker ps`
- 检查后端日志: `docker logs docker-question-194`

### 2. 数据库连接错误
- 确认 PostgreSQL 已启动
- 查看数据库日志

### 3. JWT Token 过期
- 默认 Token 有效期 24 小时
- 重新登录获取新 Token
