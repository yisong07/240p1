import axios, { AxiosInstance } from 'axios';
import { useAuthStore } from '@/store/auth';
import {
  ApiResponse,
  LoginRequest,
  LoginResponse,
  Department,
  HeadcountSummary,
  HeadcountBudget,
  Position,
  HeadcountRequest,
  PageData,
  CreateRequestRequest,
  AuditLog,
} from '@/types';

const api: AxiosInstance = axios.create({
  baseURL: '/api',
  timeout: 30000,
});

api.interceptors.request.use(
  (config) => {
    const token = useAuthStore.getState().token;
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

api.interceptors.response.use(
  (response) => {
    return response;
  },
  (error) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().logout();
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export const authApi = {
  login: async (data: LoginRequest): Promise<ApiResponse<LoginResponse>> => {
    const response = await api.post('/login', data);
    return response.data;
  },

  getUserInfo: async (): Promise<ApiResponse<any>> => {
    const response = await api.get('/user/info');
    return response.data;
  },
};

export const departmentApi = {
  list: async (): Promise<ApiResponse<Department[]>> => {
    const response = await api.get('/departments');
    return response.data;
  },

  get: async (id: number): Promise<ApiResponse<Department>> => {
    const response = await api.get(`/departments/${id}`);
    return response.data;
  },
};

export const headcountApi = {
  getSummary: async (year?: number): Promise<ApiResponse<HeadcountSummary[]>> => {
    const params: Record<string, any> = {};
    if (year) params.year = year;
    const response = await api.get('/headcount/summary', { params });
    return response.data;
  },

  getDepartmentDetail: async (id: number, year?: number): Promise<ApiResponse<HeadcountBudget>> => {
    const params: Record<string, any> = {};
    if (year) params.year = year;
    const response = await api.get(`/headcount/departments/${id}`, { params });
    return response.data;
  },

  getPositionsByDepartment: async (id: number): Promise<ApiResponse<Position[]>> => {
    const response = await api.get(`/headcount/departments/${id}/positions`);
    return response.data;
  },
};

export const requestApi = {
  create: async (data: CreateRequestRequest): Promise<ApiResponse<HeadcountRequest>> => {
    const response = await api.post('/headcount/requests', data);
    return response.data;
  },

  getMyRequests: async (params?: {
    page?: number;
    page_size?: number;
    status?: string;
  }): Promise<ApiResponse<PageData<HeadcountRequest>>> => {
    const response = await api.get('/headcount/requests/my', { params });
    return response.data;
  },

  getApprovalList: async (params?: {
    page?: number;
    page_size?: number;
    status?: string;
  }): Promise<ApiResponse<PageData<HeadcountRequest>>> => {
    const response = await api.get('/headcount/requests', { params });
    return response.data;
  },

  get: async (id: number): Promise<ApiResponse<HeadcountRequest>> => {
    const response = await api.get(`/headcount/requests/${id}`);
    return response.data;
  },

  approve: async (id: number, comment?: string): Promise<ApiResponse<any>> => {
    const response = await api.post(`/headcount/requests/${id}/approve`, { comment });
    return response.data;
  },

  reject: async (id: number, comment?: string): Promise<ApiResponse<any>> => {
    const response = await api.post(`/headcount/requests/${id}/reject`, { comment });
    return response.data;
  },

  release: async (id: number): Promise<ApiResponse<any>> => {
    const response = await api.post(`/headcount/requests/${id}/release`);
    return response.data;
  },
};

export const auditLogApi = {
  list: async (params?: {
    page?: number;
    page_size?: number;
    request_id?: number;
  }): Promise<ApiResponse<PageData<AuditLog>>> => {
    const response = await api.get('/audit-logs', { params });
    return response.data;
  },
};

export default api;
