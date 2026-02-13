<script>
  import { api } from "../api";

  let email = "";
  let password = "";
  let msg = "";

  async function login() {
    const res = await api("/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });

    msg = res.message || "Login failed";
  }
</script>

<h2>Login</h2>

<input placeholder="Email" bind:value={email} />
<input type="password" placeholder="Password" bind:value={password} />

<button on:click={login}>Login</button>

<p>{msg}</p>
