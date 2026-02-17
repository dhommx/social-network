<script>
  import { api } from "../api";

  let email="", password="", firstName="", lastName="";
  let dob="", nickname="", about="";
  let avatarFile;
  let msg="";

  function handleFileChange(e) {
    avatarFile = e.target.files[0];
  }

  async function register() {
    const form = new FormData();

    form.append("email", email);
    form.append("password", password);
    form.append("firstName", firstName);
    form.append("lastName", lastName);
    form.append("dob", dob);
    form.append("nickname", nickname);
    form.append("about", about);

    if (avatarFile) form.append("avatar", avatarFile);

    try {
      const res = await api("/register", {
        method: "POST",
        body: form
      });
      msg = res.message;
    } catch (e) {
      msg = e.message;
    }
  }
</script>

<h2>Register</h2>

<input placeholder="Email" bind:value={email}/>
<input type="password" placeholder="Password" bind:value={password}/>
<input placeholder="First Name" bind:value={firstName}/>
<input placeholder="Last Name" bind:value={lastName}/>
<input type="date" bind:value={dob}/>
<input placeholder="Nickname (optional)" bind:value={nickname}/>
<textarea placeholder="About me (optional)" bind:value={about}></textarea>

<input type="file" accept="image/*" on:change={handleFileChange}/>

<button on:click={register}>Register</button>

<p>{msg}</p>
