<script setup>
import { ref } from 'vue'

const password = ref('')
const message = ref('')
const token = ref('')       // the ticket from Java
const status = ref('')
const mode = ref('')        // '' means upload and download// running or stopped
const command = ref('')     // what you are typing
const lines = ref([])       // everything shown in the terminal
const picker = ref(null)        // will point to the "Choose File" box

function runCommand() {
  const parts = command.value.trim().split(' ')   // "get notes.txt" -> ["get","notes.txt"]

  lines.value.push('> ' + command.value)

  if ((parts[0] === 'get' || parts[0] === 'put') && parts.length === 2) {
    if (parts[0] === 'get') {
      downloadFile(parts[1])
    } else {
      uploadFile(parts[1])

    }
  } else {
    lines.value.push('Only "get <file>" or "put <file>" is allowed')
  }

  command.value = ''        // clear the input
}
async function downloadFile(name) {
  const response = await fetch('/api/files/' + encodeURIComponent(name), {
    headers: { 'Authorization': 'Bearer ' + token.value }
  })

  if (!response.ok) {
    lines.value.push('Download failed')
    return
  }

  const file = await response.blob()           // the file's contents
  const link = document.createElement('a')     // an invisible link
  link.href = URL.createObjectURL(file)
  link.download = name                         // save it with this name
  link.click()                                 // "click" it
  URL.revokeObjectURL(link.href)

  lines.value.push('Downloaded ' + name)
}

async function uploadFile(name) {
  const file = picker.value.files[0]          // the file you chose
  if (!file) {
    lines.value.push('Choose a file first')
    return
  }

  const form = new FormData()                 // a parcel for the file
  form.append('file', file)

  const response = await fetch('/api/files/' + encodeURIComponent(name), {
    method: 'POST',
    headers: { 'Authorization': 'Bearer ' + token.value },
    body: form
  })

  if (response.ok) {
    lines.value.push('Uploaded ' + name)
  } else {
    const data = await response.json().catch(() => ({}))
    lines.value.push('Upload failed: ' + (data.message || response.status))
  }
}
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
    <h3>Terminal</h3>
    <pre>{{ lines.join('\n') }}</pre>
    <input type="file" ref="picker">      <!-- add this line -->
    <input v-model="command" @keyup.enter="runCommand" placeholder="get notes.txt">
  </div>
</template>