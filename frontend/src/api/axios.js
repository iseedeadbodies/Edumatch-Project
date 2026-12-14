import axios from 'axios';

// Адрес API берётся из VITE_API_URL; по умолчанию — тот же домен (/api/v1), см. vite.config.js и nginx.
const api = axios.create({ baseURL: import.meta.env.VITE_API_URL || '/api/v1' });

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401 && localStorage.getItem('token')) {
      localStorage.removeItem('token');
      window.location.href = '/login';
    }
    return Promise.reject(err);
  },
);

// errorMessage достаёт понятный текст ошибки из ответа сервера.
export function errorMessage(err) {
  const data = err?.response?.data;
  if (data?.fields) {
    return `${data.error}: ${Object.entries(data.fields).map(([k, v]) => `${k} — ${v}`).join('; ')}`;
  }
  if (data?.error) return data.error;
  if (err?.request && !err?.response) return 'Сервер недоступен. Проверьте подключение.';
  return 'Что-то пошло не так';
}

export function fieldErrors(err) {
  return err?.response?.data?.fields || {};
}

export default api;
