<script>
  import { api } from "../api";

  let email = "";
  let password = "";
  let first_name = "";
  let last_name = "";
  let dob = "";
  let msg = "";

  async function register() {
    const res = await api("/register", {
      method: "POST",
      body: JSON.stringify({
        email,
        password,
        first_name,
        last_name,
        dob,
      }),
    });

    msg = res.message || "Register failed";
  }
</script>

<h2>Register</h2>

<input placeholder="Email" bind:value={email} />
<input type="password" placeholder="Password" bind:value={password} />
<input placeholder="First Name" bind:value={first_name} />
<input placeholder="Last Name" bind:value={last_name} />
<input type="date" bind:value={dob} />

<button on:click={register}>Register</button>

<p>{msg}</p>
