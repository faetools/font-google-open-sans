Import the module and module-css-bundler in the site's configuration, and have the page's head render `head/css` of module-css-bundler:

```yaml
module:
  imports:
    - path: github.com/faetools/module-css-bundler
    - path: github.com/faetools/font-google-open-sans
```

Then name the font in the site's CSS:

```css
body {
	font-family: 'Open Sans', sans-serif;
}
```

The stylesheet declares the faces of the subsets a language's `fontSubsets` parameter names, and latin where it names none. The subsets are cyrillic, cyrillic-ext, greek, greek-ext, hebrew, latin, latin-ext, math, symbols and vietnamese:

```yaml
languages:
  vi:
    params:
      fontSubsets: [latin, vietnamese]
```
