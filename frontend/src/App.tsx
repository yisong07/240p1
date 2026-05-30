import React from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { useAuthStore } from '@/store/auth';
import LoginPage from '@/pages/Login';
import DashboardPage from '@/pages/Dashboard';
import DepartmentDetailPage from '@/pages/DepartmentDetail';
import RequestPage from '@/pages/Request';
import ApprovalPage from '@/pages/Approval';
import MainLayout from '@/components/Layout/MainLayout';

interface ProtectedRouteProps {
  children: React.ReactNode;
  requireHRD?: boolean;
}

const ProtectedRoute: React.FC<ProtectedRouteProps> = ({ children, requireHRD = false }) => {
  const { token, isHRD } = useAuthStore();

  if (!token) {
    return <Navigate to="/login" replace />;
  }

  if (requireHRD && !isHRD) {
    return <Navigate to="/" replace />;
  }

  return <MainLayout>{children}</MainLayout>;
};

const App: React.FC = () => {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/"
          element={
            <ProtectedRoute>
              <DashboardPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/departments"
          element={
            <ProtectedRoute>
              <DepartmentDetailPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/requests/create"
          element={
            <ProtectedRoute>
              <RequestPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/approvals"
          element={
            <ProtectedRoute requireHRD>
              <ApprovalPage />
            </ProtectedRoute>
          }
        />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
};

export default App;
