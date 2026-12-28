<script setup>
import { ref } from 'vue'

const password = ref('')
const message = ref('')
const token = ref('')       // the ticket from Java
const status = ref('')
const mode = ref('')        // '' means upload and download// running or stopped

async function login() {
  const response = await fetch('/api/login', {
    headers: { 'X-Password': password.value }
  })

  if (response.ok) {
    token.value = await response.text()   // keep the ticket
    message.value = ''
    getStatus()
  } else {
    message.value = 'Wrong password'
  }
}

async function getStatus() {
  const response = await fetch('/api/status', {
    headers: { 'Authorization': 'Bearer ' + token.value }
  })
  const data = await response.json()
  status.value = data.status
}
async function control(action) {          // action is 'start' or 'stop'
  let url = '/api/' + action
  if (action === 'start' && mode.value) {
    url = url + '?mode=' + mode.value
  }

  const response = await fetch(url, {
    headers: { 'Authorization': 'Bearer ' + token.value }
  })

  if (response.status === 403) {
    message.value = 'Only the admin can do this'
    return
  }

  const data = await response.json()
  message.value = data.message || ''      // shows an error, if there is one
  getStatus()                             // refresh Running / Stopped
}
</script>

<template>
  <h1>TFTP Server</h1>

  <div v-if="!token">
    <input v-model="password" type="password" placeholder="Password">
    <button @click="login">Log in</button>
    <p>{{ message }}</p>
  </div>

  <div v-else>
    <p>Server is: {{ status }}</p>
    <select v-model="mode">
      <option value="">Upload and download</option>
      <option value="download">Download only</option>
      <option value="upload">Upload only</option>
    </select>
    <button @click="control('start')">Start</button>
    <button @click="control('stop')">Stop</button>
    <p>{{ message }}</p>
  </div>
</template>