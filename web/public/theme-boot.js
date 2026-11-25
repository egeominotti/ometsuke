/* Sets the stored theme on <html> before the first paint, so a choice that differs from the
   system's does not flash. It is an external file, not an inline script, to keep the page free of
   inline code. Same key and values as src/app/theme/ThemeProvider.tsx, which takes over once React
   has mounted. `system` and any other value leave the attribute unset: the media query decides. */
;(function () {
  try {
    var choice = localStorage.getItem('ometsuke.theme')
    if (choice === 'dark' || choice === 'light') document.documentElement.setAttribute('data-theme', choice)
  } catch {
    // Storage is blocked: the system's scheme applies.
  }
})()
