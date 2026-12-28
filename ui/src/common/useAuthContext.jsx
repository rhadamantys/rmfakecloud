import React, { useEffect, useReducer } from "react";
import apiService from "../services/api.service";

let user = localStorage.getItem("currentUser")
  ? JSON.parse(localStorage.getItem("currentUser"))
  : null;

export const initialState = {
  user: "" || user,
  loading: !user,
  errorMessage: null,
};
const AuthStateContext = React.createContext();

export function useAuthState() {
  const context = React.useContext(AuthStateContext);
  if (context === undefined) {
    throw new Error("useAuthState must be used within a AuthProvider");
  }

  return context;
}

export const AuthProvider = ({ children }) => {
  const [state, dispatch] = useReducer(authReducer, initialState);
  useEffect(() => {
    if (state.user) return;
    apiService.oidcSession()
      .then((user) => dispatch({ type: "LOGIN_SUCCESS", payload: { user } }))
      .catch(() => dispatch({ type: "AUTH_READY" }));
  }, [state.user]);

  return (
    <AuthStateContext.Provider value={{ state, dispatch }}>
      {children}
    </AuthStateContext.Provider>
  );
};

function authReducer(initialState, action) {
  switch (action.type) {
    case "REQUEST_LOGIN":
      return {
        ...initialState,
        loading: true,
      };
    case "LOGIN_SUCCESS":
      return {
        ...initialState,
        user: action.payload.user,
        loading: false,
      };
    case "LOGOUT":
      return {
        ...initialState,
        user: "",
      };

    case "LOGIN_ERROR":
      return {
        ...initialState,
        loading: false,
        errorMessage: action.error,
      };
    case "AUTH_READY":
      return { ...initialState, user: null, loading: false };

    default:
      throw new Error(`Unhandled action type: ${action.type}`);
  }
}
