# Browser Console Diagnostic Steps

Open the browser console (F12 → Console tab) on `https://frontend.billyronks.net` and run these commands:

## Step 1: Check if JWT token exists
```javascript
console.log("Token:", localStorage.getItem('auth_token'));
```

If this returns `null`, you need to generate a token first:
1. Navigate to the "Tokens" page in the dashboard
2. Fill in Tenant ID and Scopes
3. Click "Generate Token"
4. The token will be automatically saved

## Step 2: Test the API endpoint directly
```javascript
fetch('/api/v1/services', {
  headers: {
    'Authorization': 'Bearer ' + localStorage.getItem('auth_token')
  }
})
.then(r => r.json())
.then(d => console.log('Services:', d))
.catch(e => console.error('Error:', e));
```

## Step 3: Check network tab
1. Open Network tab (F12 → Network)
2. Refresh the Service Registry page
3. Look for the `/api/v1/services` request
4. Check the Response tab
   - If **401**: No valid token (go to Tokens page)
   - If **Empty array []**: Backend has no services (this shouldn't happen)
   - If **Error**: Check the error message
