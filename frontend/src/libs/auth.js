import Cookies from 'js-cookie';

const TOKEN_KEY = 'wms_token';
const USER_KEY = 'wms_user';

export const saveAuth = (token, user) => {
  Cookies.set(TOKEN_KEY, token, { expires: 1 });
  Cookies.set(USER_KEY, JSON.stringify(user), { expires: 1 });
};

export const getToken = () => Cookies.get(TOKEN_KEY);

export const getUser = () => {
  try {
    return JSON.parse(Cookies.get(USER_KEY) || 'null');
  } catch {
    return null;
  }
};

export const clearAuth = () => {
  Cookies.remove(TOKEN_KEY);
  Cookies.remove(USER_KEY);
};

export const isAuthenticated = () => !!getToken();
