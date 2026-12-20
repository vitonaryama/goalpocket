import axios from 'axios';

const TOKEN_KEY = 'goalpocket_token';

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 10000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY);
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    const isAuthRoute =
      error.config?.url?.includes('/auth/login') ||
      error.config?.url?.includes('/auth/register');

    if (error.response?.status === 401 && !isAuthRoute) {
      localStorage.removeItem(TOKEN_KEY);
      window.dispatchEvent(new Event('gp:unauthorized'));
    }

    return Promise.reject(error);
  }
);

export function getApiErrorMessage(err, fallback = 'Terjadi kesalahan. Silakan coba lagi.') {
  if (!err?.response) {
    if (err?.code === 'ECONNABORTED') {
      return 'Koneksi ke server melebihi batas waktu. Periksa koneksi kamu.';
    }
    return 'Tidak dapat terhubung ke server. Pastikan backend sedang berjalan.';
  }
  return err.response?.data?.message || fallback;
}

export function getStoredToken() {
  return localStorage.getItem(TOKEN_KEY);
}

export function setStoredToken(token) {
  localStorage.setItem(TOKEN_KEY, token);
}

export function clearStoredToken() {
  localStorage.removeItem(TOKEN_KEY);
}

export default api;
