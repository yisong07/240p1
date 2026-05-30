export interface User {
  id: number;
  username: string;
  real_name: string;
  role: 'hrbp' | 'hrd';
  email: string;
  created_at: string;
  updated_at: string;
}

export interface Department {
  id: number;
  code: string;
  name: string;
  parent_id?: number;
  manager_id?: number;
  description: string;
  created_at: string;
  updated_at: string;
  parent?: Department;
}

export interface Position {
  id: number;
  code: string;
  name: string;
  department_id: number;
  level: string;
  description: string;
  created_at: string;
  updated_at: string;
  department?: Department;
}

export interface HeadcountBudget {
  id: number;
  department_id: number;
  year: number;
  total_count: number;
  used_count: number;
  remaining_count: number;
  created_at: string;
  updated_at: string;
  department?: Department;
}

export interface HeadcountSummary {
  department_id: number;
  department_name: string;
  total_count: number;
  used_count: number;
  remaining_count: number;
  utilization: string;
}

export type RequestStatus = 'submitted' | 'approved' | 'rejected' | 'released';

export interface HeadcountRequest {
  id: number;
  request_no: string;
  department_id: number;
  position_id: number;
  requester_id: number;
  reason: string;
  expected_headcount: number;
  status: RequestStatus;
  approver_id?: number;
  approval_comment?: string;
  approved_at?: string;
  created_at: string;
  updated_at: string;
  department?: Department;
  position?: Position;
  requester?: User;
  approver?: User;
}

export interface AuditLog {
  id: number;
  request_id?: number;
  user_id: number;
  action: string;
  from_status?: string;
  to_status?: string;
  details: string;
  ip_address: string;
  created_at: string;
  request?: HeadcountRequest;
  user?: User;
}

export interface ApiResponse<T = any> {
  code: number;
  message: string;
  data: T;
}

export interface PageData<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
  total_page: number;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user_info: User;
}

export interface CreateRequestRequest {
  department_id: number;
  position_id: number;
  reason: string;
  expected_headcount: number;
}
