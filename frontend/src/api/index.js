import api from './client';

export const authApi = {
  register: (payload) => api.post('/auth/register', payload),
  login: (payload) => api.post('/auth/login', payload),
  logout: () => api.post('/auth/logout'),
  me: () => api.get('/auth/me'),
};

export const profileApi = {
  get: () => api.get('/profile'),
  update: (payload) => api.put('/profile', payload),
  getReminder: () => api.get('/profile/reminder'),
  updateReminder: (payload) => api.put('/profile/reminder', payload),
};

export const dashboardApi = {
  get: () => api.get('/dashboard'),
};

export const goalApi = {
  list: (status) => api.get('/goals', { params: status ? { status } : {} }),
  get: (id) => api.get(`/goals/${id}`),
  create: (payload) => api.post('/goals', payload),
  update: (id, payload) => api.put(`/goals/${id}`, payload),
  updatePlan: (id, monthly_plan) => api.patch(`/goals/${id}/plan`, { monthly_plan }),
  remove: (id) => api.delete(`/goals/${id}`),
};

export const transactionApi = {
  list: (goalId) => api.get(`/goals/${goalId}/transactions`),
  create: (goalId, payload) => api.post(`/goals/${goalId}/transactions`, payload),
  remove: (goalId, txId) => api.delete(`/goals/${goalId}/transactions/${txId}`),
};

export const calculatorApi = {
  recommendation: (payload) => api.post('/calculator/recommendation', payload),
  simulation: (payload) => api.post('/simulation/calculate', payload),
};

export const financialApi = {
  getAnalysis: () => api.get('/financial-analysis'),
  saveAnalysis: (payload) => api.put('/financial-analysis', payload),
  getHistory: () => api.get('/financial-records'),
};
