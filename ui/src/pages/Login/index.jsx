import React, { useEffect, useState } from "react";
import { useHistory } from "react-router-dom";
import { Button, Form } from "react-bootstrap";

import { useAuthState } from "../../common/useAuthContext";
import { loginUser } from "../../common/actions";
import apiService from "../../services/api.service";

import styles from "./Login.module.scss";

const Login = () => {
  let history = useHistory();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [oidcEnabled, setOidcEnabled] = useState(false);
  const [oidcStatusLoading, setOidcStatusLoading] = useState(true);

  const { state, dispatch } = useAuthState(); //read the values of loading and errorMessage from context
  const { errorMessage, loading } = state;
  useEffect(() => {
    apiService.oidcEnabled().then(setOidcEnabled).finally(() => setOidcStatusLoading(false));
  }, []);
  useEffect(() => { if (state.user) history.replace("/"); }, [state.user, history]);

  const hostname = window.location.hostname.replace(/^\[|\]$/g, "");
  const isIPv4 = hostname.split(".").length === 4 && hostname.split(".").every((part) => /^\d+$/.test(part) && Number(part) <= 255);
  const isLocalHost = isIPv4 || hostname.includes(":") || hostname.toLowerCase() === "localhost";
  const showLocalLogin = !oidcEnabled || isLocalHost;

  const handleLogin = async (e) => {
    e.preventDefault();

    let payload = { email: username, password };
    try {
      await loginUser(dispatch, payload);
      history.push("/documents"); //TODO: usenavigate or return redirect
    } catch (error) {
      console.log(error);
    }
  };

  return (
    <div className={styles.container}>
      <div className={styles.formContainer}>
        {errorMessage ? <p className={styles.error}>{errorMessage}</p> : null}
        {!oidcStatusLoading && oidcEnabled && <Button className="mb-3" onClick={() => { window.location.href = "/ui/api/oidc/login"; }}>Login with Authentik</Button>}

        {!oidcStatusLoading && showLocalLogin && <Form>
          <Form.Group className="mb-3">
            <Form.Label htmlFor="username">Username</Form.Label>
            <Form.Control
              id="username"
              value={username}
              autoFocus
              onChange={(e) => setUsername(e.target.value)}
              disabled={loading}
              placeholder="Username" 
              autoComplete="username"
              />
          </Form.Group>

          <Form.Group className="mb-3">
            <Form.Label htmlFor="password">Password</Form.Label>
            <Form.Control
              type="password"
              id="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              disabled={loading}
              placeholder="Password" 
              autoComplete="current-password"
              />
          </Form.Group>

          <Button type="submit" onClick={handleLogin} disabled={loading}>
            Login
          </Button>
        </Form>}

      </div>
    </div>
  );
};

export default Login;
