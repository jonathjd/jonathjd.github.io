<?xml version="1.0" encoding="UTF-8"?>
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="html" encoding="UTF-8"/>
  <xsl:template match="/">
    <html>
      <head>
        <title><xsl:value-of select="rss/channel/title"/> - RSS Feed</title>
        <link rel="preconnect" href="https://fonts.googleapis.com"/>
        <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Literata:opsz,wght@7..72,400..600&amp;family=Silkscreen&amp;display=swap"/>
        <!-- Palette mirrors static/style.css -->
        <style>
          :root {
            --c-bg: #fafaf9; --c-text: #1c1917; --c-text-muted: #57534e;
            --c-border: #e7e5e4; --c-border-strong: #d6d3d1;
            --c-accent: #991b1b; --c-amber: #d97706;
          }
          @media (prefers-color-scheme: dark) {
            :root {
              --c-bg: #0c0a09; --c-text: #fafaf9; --c-text-muted: #a8a29e;
              --c-border: #292524; --c-border-strong: #44403c;
              --c-accent: #fca5a5; --c-amber: #fbbf24;
            }
          }
          * { box-sizing: border-box; margin: 0; padding: 0; }
          body {
            font-family: 'Literata', Georgia, serif;
            background: var(--c-bg);
            color: var(--c-text);
            line-height: 1.6;
            padding: 2rem;
            max-width: 42rem;
            margin: 0 auto;
          }
          a { color: var(--c-accent); }
          h1 {
            font-family: 'Silkscreen', Georgia, serif;
            font-weight: 400;
            font-size: 1.4rem;
            margin-bottom: 0.5rem;
          }
          h1::after {
            content: "";
            display: inline-block;
            width: 0.5em; height: 0.9em;
            margin-left: 0.25em;
            vertical-align: -0.1em;
            background: var(--c-amber);
          }
          .meta { color: var(--c-text-muted); font-size: 0.9rem; margin-bottom: 2rem; }
          .subscribe {
            display: inline-block;
            font-family: 'Silkscreen', Georgia, serif;
            background: var(--c-accent);
            color: var(--c-bg);
            border: 2px solid var(--c-text);
            box-shadow: 3px 3px 0 var(--c-text);
            padding: 0.4rem 0.9rem;
            text-decoration: none;
            font-size: 0.8rem;
            margin-bottom: 2rem;
          }
          .subscribe:active { transform: translate(3px, 3px); box-shadow: none; }
          .item {
            padding: 1rem 0;
            border-bottom: 1px solid var(--c-border);
          }
          .item:last-child { border-bottom: none; }
          .item h2 { font-size: 1.1rem; margin-bottom: 0.25rem; }
          .item h2 a { color: inherit; text-decoration: none; }
          .item h2 a:hover { color: var(--c-accent); }
          .item time { font-size: 0.8rem; color: var(--c-text-muted); }
          .item p { margin-top: 0.5rem; font-size: 0.95rem; color: var(--c-text-muted); }
        </style>
      </head>
      <body>
        <h1><xsl:value-of select="rss/channel/title"/></h1>
        <p class="meta">
          This is an RSS feed. Copy the URL into your feed reader to subscribe.
        </p>
        <a class="subscribe" href="{rss/channel/link}">← Back to site</a>
        <div class="items">
          <xsl:for-each select="rss/channel/item">
            <div class="item">
              <h2><a href="{link}"><xsl:value-of select="title"/></a></h2>
              <time><xsl:value-of select="pubDate"/></time>
              <p><xsl:value-of select="description"/></p>
            </div>
          </xsl:for-each>
        </div>
      </body>
    </html>
  </xsl:template>
</xsl:stylesheet>
