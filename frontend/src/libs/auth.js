import Cookies from "js-cookie";

const TOKEN_KEY = "wms_token";
const USER_KEY = "wms_user";

const cookieOptions = () => ({
  expires: 1,
  sameSite: "strict",
  secure: window.location.protocol === "https:",
});

export const saveUser = (user) => Cookies.set(USER_KEY, JSON.stringify(user), cookieOptions());

export const saveAuth = (token, user) => {
  Cookies.set(TOKEN_KEY, token, cookieOptions());
  saveUser(user);
};

export const getToken = () => Cookies.get(TOKEN_KEY);

export const getUser = () => {
  try {
    return JSON.parse(Cookies.get(USER_KEY) || "null");
  } catch {
    return null;
  }
};

export const clearAuth = () => {
  Cookies.remove(TOKEN_KEY);
  Cookies.remove(USER_KEY);
};

export const isAuthenticated = () => !!getToken();
