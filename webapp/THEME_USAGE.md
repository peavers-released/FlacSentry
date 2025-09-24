# DaisyUI Theme Usage Guide

## Available Themes
The following themes are configured and ready to use:
- `light` (default)
- `dark` (auto-applied based on system preference)
- `dracula`
- `cupcake`
- `cyberpunk`
- `forest`
- `aqua`
- `retro`
- `synthwave`
- `valentine`
- `halloween`
- `garden`
- `lofi`
- `pastel`
- `fantasy`
- `wireframe`
- `black`
- `luxury`
- `cmyk`

## How to Switch Themes Programmatically

### Method 1: Set theme on the document root
```javascript
// Set theme for the entire application
document.documentElement.setAttribute('data-theme', 'dracula');
```

### Method 2: Set theme on specific elements
```javascript
// Set theme for a specific component
const element = document.getElementById('my-component');
element.setAttribute('data-theme', 'cyberpunk');
```

### Method 3: React Hook for Theme Management
```jsx
import { useEffect, useState } from 'react';

export function useTheme() {
  const [theme, setTheme] = useState('light');

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
  }, [theme]);

  return { theme, setTheme };
}

// Usage in component
function MyComponent() {
  const { theme, setTheme } = useTheme();

  return (
    <div>
      <select
        value={theme}
        onChange={(e) => setTheme(e.target.value)}
        className="select select-bordered"
      >
        <option value="light">Light</option>
        <option value="dark">Dark</option>
        <option value="dracula">Dracula</option>
        <option value="cyberpunk">Cyberpunk</option>
      </select>
    </div>
  );
}
```

### Method 4: Using localStorage for persistence
```javascript
// Save theme preference
function setTheme(themeName) {
  document.documentElement.setAttribute('data-theme', themeName);
  localStorage.setItem('theme', themeName);
}

// Load saved theme on app start
function loadTheme() {
  const savedTheme = localStorage.getItem('theme') || 'light';
  document.documentElement.setAttribute('data-theme', savedTheme);
  return savedTheme;
}
```

## CSS Classes
All DaisyUI components will automatically adapt to the selected theme. No additional CSS classes are needed - just use the standard DaisyUI classes like:
- `btn btn-primary`
- `card bg-base-100`
- `navbar bg-base-200`
- etc.

The theme colors are applied automatically through CSS custom properties.