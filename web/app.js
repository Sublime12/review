const EXPAND_DOWN_ICON = '<svg width="12" height="12" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="m8.177 14.323 2.896-2.896a.25.25 0 0 0-.177-.427H8.75V7.764a.75.75 0 1 0-1.5 0V11H5.104a.25.25 0 0 0-.177.427l2.896 2.896a.25.25 0 0 0 .354 0ZM2.25 5a.75.75 0 0 0 0-1.5h-.5a.75.75 0 0 0 0 1.5h.5ZM6 4.25a.75.75 0 0 1-.75.75h-.5a.75.75 0 0 1 0-1.5h.5a.75.75 0 0 1 .75.75ZM8.25 5a.75.75 0 0 0 0-1.5h-.5a.75.75 0 0 0 0 1.5h.5ZM12 4.25a.75.75 0 0 1-.75.75h-.5a.75.75 0 0 1 0-1.5h.5a.75.75 0 0 1 .75.75Zm2.25.75a.75.75 0 0 0 0-1.5h-.5a.75.75 0 0 0 0 1.5h.5Z"/></svg>';
const EXPAND_UP_ICON = '<svg width="12" height="12" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M7.823 1.677 4.927 4.573A.25.25 0 0 0 5.104 5H7.25v3.236a.75.75 0 1 0 1.5 0V5h2.146a.25.25 0 0 0 .177-.427L8.177 1.677a.25.25 0 0 0-.354 0ZM13.75 11a.75.75 0 0 0 0 1.5h.5a.75.75 0 0 0 0-1.5h-.5Zm-3.75.75a.75.75 0 0 1 .75-.75h.5a.75.75 0 0 1 0 1.5h-.5a.75.75 0 0 1-.75-.75ZM7.75 11a.75.75 0 0 0 0 1.5h.5a.75.75 0 0 0 0-1.5h-.5ZM4 11.75a.75.75 0 0 1 .75-.75h.5a.75.75 0 0 1 0 1.5h-.5a.75.75 0 0 1-.75-.75ZM1.75 11a.75.75 0 0 0 0 1.5h.5a.75.75 0 0 0 0-1.5h-.5Z"/></svg>';

function reviewApp() {
  let activeCodeCursorRow = null;
  let activeCodeCursorCtn = null;

  return {
    branch: 'HEAD',
    repoRoot: '',
    projectName: '',
    ref: '',
    diffMode: 'all',
    viewMode: 'line-by-line',
    contextLines: 3,
    wrapLines: true,
    diffText: '',
    diffError: '',
    comments: [],
    inlineQuestions: [],
    loading: true,
    empty: false,
    toastMessage: '',
    toastVisible: false,
    toastTimer: null,
    sidebarOpen: true,
    sidebarWidth: 290,
    isResizingSidebar: false,
    fileFilter: '',
    fileFilterRegex: false,
    fileFilterExclude: false,
    fileFilterError: '',
    activeFile: '',
    filesList: [],
    treeNodes: [],
    fileTotalLines: {},
    codebaseTotalLines: 0,
    codebaseFile: null,
    generalComposerOpen: false,
    generalDraft: '',
    commentsModalOpen: false,
    commentsModalHeight: null,
    shortcutsModalOpen: false,
    agentModalOpen: false,
    agentSettingsOpen: false,
    agentConfig: {
      provider: 'anthropic',
      model: 'claude-sonnet-4-20250514',
      baseUrl: 'https://api.anthropic.com',
      cliCommand: 'claude -p',
      hasApiKey: false,
      envKeySet: false,
      sessionHarness: '',
      sessionId: '',
      sessionTitle: ''
    },
    agentConfigForm: {
      provider: 'anthropic',
      model: 'claude-sonnet-4-20250514',
      baseUrl: 'https://api.anthropic.com',
      cliCommand: 'claude -p',
      apiKey: '',
      sessionHarness: '',
      sessionId: '',
      sessionTitle: ''
    },
    agentLocalSessions: [],
    agentLocalSessionsLoading: false,
    agentSessionsListHeight: null,
    isResizingAgentSessions: false,
    agentAgyAvailable: false,
    agentClaudeAvailable: false,
    agentMessages: [],
    agentDraft: '',
    agentIncludeComments: true,
    agentSending: false,
    agentSavingConfig: false,
    agentError: '',
    sessionsModalOpen: false,
    sessionsModalHeight: null,
    feedbackModalOpen: false,
    feedbackModalHeight: null,
    feedbackFilePath: '',
    feedbackEntries: [],
    feedbackLoading: false,
    feedbackSubmitting: false,
    feedbackError: '',
    feedbackKind: 'bug',
    feedbackTitle: '',
    feedbackDescription: '',
    lspModalHeight: null,
    resizingModalKey: '',
    sessions: [],
    activeSessionId: '',
    newSessionName: '',
    renamingSessionId: null,
    renamingSessionDraft: '',
    inspectedSessionId: null,
    lspModalOpen: false,
    lspStatusLoading: false,
    lspPollTimer: null,
    lspStatus: {
      masonBinDir: '',
      masonBinFound: false,
      servers: []
    },
    lspCursor: null,
    codeCursor: null,
    codeCursorDesiredCol: 0,
    lspPendingPrefix: '',
    lspPrefixTimer: null,
    lspPopover: {
      open: false,
      loading: false,
      locationsLoading: false,
      x: 0,
      y: 0,
      file: '',
      line: 0,
      character: 0,
      symbol: '',
      language: '',
      server: '',
      available: true,
      contents: '',
      error: '',
      locations: [],
      locationsLabel: '',
      locationsMessage: ''
    },
    _lspListenersBound: false,
    commentsModalFilter: 'all',
    commentsPromptPreview: false,
    promptPreviewText: '',
    confirmClearAll: false,
    editingCommentId: null,
    editingCommentDraft: '',
    viewedFiles: {},
    scrollSpyPausedUntil: 0,
    loadRequestId: 0,
    userChangedDiffMode: false,
    userChangedViewMode: false,
    userChangedContext: false,
    userChangedWrap: false,
    userChangedSidebar: false,
    initialized: false,
    _shortcutsBound: false,
    _historyBound: false,
    _restoringHistory: false,
    _urlSetRef: false,
    _crossingCodebaseFile: false,
    scrollObserver: null,
    diffResizeObserver: null,
    splitSyncRaf: null,
    splitSyncScope: null,
    hljs: null,

    get generalComments() {
      if (!this.comments || !this.comments.length) return [];
      return this.comments.filter(c => !c.filePath);
    },

    get commentBreakdown() {
      const counts = { general: 0, file: 0, inline: 0 };
      for (const c of (this.comments || [])) {
        if (!c.filePath) counts.general++;
        else if (c.line <= 0) counts.file++;
        else counts.inline++;
      }
      return counts;
    },

    get filteredModalComments() {
      const list = this.comments || [];
      switch (this.commentsModalFilter) {
        case 'general': return list.filter(c => !c.filePath);
        case 'file': return list.filter(c => c.filePath && c.line <= 0);
        case 'inline': return list.filter(c => c.filePath && c.line > 0);
        default: return list;
      }
    },

    get groupedModalComments() {
      const groupsMap = new Map();
      for (const c of this.filteredModalComments) {
        const key = c.filePath ? `file:${c.filePath}` : '__general__';
        if (!groupsMap.has(key)) {
          groupsMap.set(key, {
            key,
            filePath: c.filePath || '',
            label: c.filePath || 'General / Architecture Notes',
            items: []
          });
        }
        groupsMap.get(key).items.push(c);
      }
      return Array.from(groupsMap.values());
    },

    get totalAddedLines() {
      if (!this.filesList || !this.filesList.length) return 0;
      return this.filesList.reduce((sum, f) => sum + (f.addedLines || 0), 0);
    },

    get totalDeletedLines() {
      if (!this.filesList || !this.filesList.length) return 0;
      return this.filesList.reduce((sum, f) => sum + (f.deletedLines || 0), 0);
    },

    get totalUpdatedLines() {
      return this.totalAddedLines + this.totalDeletedLines;
    },

    isFileViewed(filePath) {
      return Boolean(this.viewedFiles && this.viewedFiles[filePath]);
    },

    get viewedCount() {
      if (!this.filesList || !this.filesList.length) return 0;
      return this.filesList.filter(f => this.isFileViewed(f.path)).length;
    },

    get viewedPercent() {
      if (!this.filesList || !this.filesList.length) return 0;
      return Math.round((this.viewedCount / this.filesList.length) * 100);
    },

    get visibleFilePaths() {
      return this.visibleTreeItems.filter(n => !n.isFolder).map(n => n.path);
    },

    get agentProviderSummary() {
      const cfg = this.agentConfig || {};
      if (cfg.provider === 'local') {
        if (cfg.sessionId) {
          const harness = cfg.sessionHarness || 'session';
          const label = cfg.sessionTitle || cfg.sessionId.slice(0, 8);
          return `${harness} · ${label}`;
        }
        return 'Connected Session · Select below';
      }
      if (cfg.provider === 'cli') {
        return `CLI · ${cfg.cliCommand || 'claude -p'}`;
      }
      if (cfg.provider === 'openai') {
        return `OpenAI · ${cfg.model || 'gpt-4o'}`;
      }
      return `Anthropic · ${cfg.model || 'claude-sonnet-4-20250514'}`;
    },

    get currentRepoSessions() {
      return (this.sessions || []).filter(s => s.isCurrentRepo);
    },

    get otherRepoSessions() {
      return (this.sessions || []).filter(s => !s.isCurrentRepo);
    },

    get lspAvailableCount() {
      const list = (this.lspStatus && this.lspStatus.servers) || [];
      return list.filter(s => s.available || s.running).length;
    },

    get lspRunningCount() {
      const list = (this.lspStatus && this.lspStatus.servers) || [];
      return list.filter(s => s.running).length;
    },

    get lspStartingCount() {
      const list = (this.lspStatus && this.lspStatus.servers) || [];
      return list.filter(s => !s.running && s.starting).length;
    },

    get lspSummaryBadge() {
      if (this.lspRunningCount > 0) {
        return `${this.lspRunningCount} running · ${this.lspAvailableCount} ready`;
      }
      if (this.lspStartingCount > 0) {
        return `${this.lspStartingCount} starting · ${this.lspAvailableCount} ready`;
      }
      return `${this.lspAvailableCount} ready`;
    },

    get lspStatusTitle() {
      if (this.lspRunningCount > 0) {
        return `Language Server (LSP) status: ${this.lspRunningCount} running`;
      }
      if (this.lspStartingCount > 0) {
        return `Language Server (LSP) status: ${this.lspStartingCount} starting...`;
      }
      return 'Language Server (LSP) status';
    },

    async init() {
      if (this.initialized) return;
      this.initialized = true;
      const initialUrl = parseUrlNavigationState(window.location.search);
      if (initialUrl.hasMode) {
        this.diffMode = initialUrl.mode;
        this.userChangedDiffMode = true;
      }
      if (initialUrl.hasRef) {
        this.ref = initialUrl.ref;
        this._urlSetRef = true;
      }
      this.setupHeaderObserver();
      this.setupDiffResizeObserver();
      this.setupKeyboardShortcuts();
      this.setupLspListeners();
      this.setupHistoryListener();
      this.$watch('fileFilter', () => this.updateFileFilter());
      await this.loadConfig();
      await this.loadStatus();
      await this.loadSessions(true);
      await this.loadComments();
      this.loadAgentConfig();
      this.loadLspStatus();
      if (this.loadRequestId === 0) {
        if (initialUrl.hasFile) {
          this.activeFile = initialUrl.file;
          if (this.diffMode === 'codebase') {
            await this.loadCodebaseFiles({
              targetFile: initialUrl.file,
              targetLine: initialUrl.line,
              targetCharacter: initialUrl.col,
              placeCursor: initialUrl.line > 0
            });
          } else {
            await this.loadDiff();
            this.focusDiffLocation(initialUrl.file, initialUrl.line, initialUrl.col, {
              placeCursor: initialUrl.line > 0
            });
          }
        } else {
          await this.loadDiff();
        }
      }
      this.syncHistoryState('replace');
    },

    setupHistoryListener() {
      if (this._historyBound) return;
      this._historyBound = true;
      window.addEventListener('popstate', (event) => {
        this.handlePopState(event);
      });
    },

    getCurrentNavigationState(overrides = {}) {
      const hasCursor = Boolean(this.codeCursor && this.codeCursor.file && this.codeCursor.line > 0);
      const file = overrides.file !== undefined ? overrides.file : (hasCursor ? this.codeCursor.file : (this.activeFile || ''));
      const rawLine = overrides.line !== undefined ? overrides.line : (hasCursor ? this.codeCursor.line : 0);
      const line = rawLine > 0 ? rawLine : 0;
      const rawCol = overrides.col !== undefined ? overrides.col : (hasCursor ? (this.codeCursor.character || 0) : 0);
      const col = line > 0 && rawCol > 0 ? rawCol : 0;
      const mode = overrides.mode !== undefined ? overrides.mode : this.diffMode;
      const ref = overrides.ref !== undefined ? overrides.ref : (this.ref || '').trim();
      return { mode, ref, file, line, col };
    },

    syncHistoryState(action = 'replace', overrides = {}) {
      if (this._restoringHistory || typeof window === 'undefined' || !window.history) return;
      const state = this.getCurrentNavigationState(overrides);
      const url = buildNavigationUrl(state);
      const currentUrl = `${window.location.pathname}${window.location.search}`;
      if (action === 'push') {
        if (url === currentUrl) {
          window.history.replaceState(state, '', url);
        } else {
          window.history.pushState(state, '', url);
        }
      } else {
        window.history.replaceState(state, '', url);
      }
    },

    async handlePopState(event) {
      this._restoringHistory = true;
      try {
        this.closeLspPopover();
        const parsed = parseUrlNavigationState(window.location.search);
        const st = event && event.state && typeof event.state === 'object' ? event.state : {};
        const targetMode = parsed.hasMode
          ? parsed.mode
          : (st.mode && VALID_DIFF_MODES.has(st.mode) ? st.mode : this.diffMode);
        const targetRef = parsed.hasRef
          ? parsed.ref
          : (typeof st.ref === 'string' ? st.ref : '');
        const targetFile = parsed.hasFile ? parsed.file : (st.file || '');
        const targetLine = parsed.line > 0 ? parsed.line : (st.line > 0 ? st.line : 0);
        const targetCol = parsed.line > 0 ? parsed.col : (st.line > 0 ? (st.col || 0) : 0);

        const modeChanged = targetMode !== this.diffMode;
        const refChanged = targetRef !== (this.ref || '').trim();

        if (modeChanged || refChanged) {
          this.diffMode = targetMode;
          this.ref = targetRef;
          this.userChangedDiffMode = true;
          if (targetMode === 'codebase') {
            await this.loadCodebaseFiles({
              targetFile,
              targetLine,
              targetCharacter: targetCol,
              placeCursor: targetLine > 0
            });
            return;
          }
          await this.loadDiff();
        }

        if (targetMode === 'codebase') {
          if (targetFile) {
            if (this.codebaseFile && this.codebaseFile.path === targetFile) {
              if (targetLine > 0) {
                this.focusCodebaseLine(targetFile, targetLine, {
                  placeCursor: true,
                  targetCharacter: targetCol
                });
              } else {
                this.clearCodeCursor();
                window.scrollTo({ top: 0, behavior: 'instant' });
              }
            } else {
              await this.openCodebaseFile(targetFile, targetLine, {
                placeCursor: targetLine > 0,
                targetCharacter: targetCol
              });
            }
          }
          return;
        }

        if (targetFile) {
          this.focusDiffLocation(targetFile, targetLine, targetCol, {
            placeCursor: targetLine > 0
          });
        } else {
          this.clearCodeCursor();
        }
      } finally {
        this._restoringHistory = false;
      }
    },

    focusDiffLocation(filePath, targetLine = 0, targetCol = 0, options = {}) {
      if (!filePath) return false;
      const fileEl = document.querySelector(`[data-file-path="${CSS.escape(filePath)}"]`);
      if (!fileEl) return false;

      if (fileEl.classList.contains('filter-hidden')) {
        this.clearFileFilter();
      }
      if (fileEl.classList.contains('is-viewed') || fileEl.querySelector('.d2h-d-none')) {
        this.applyFileCollapsedState(fileEl, false);
        this.viewedFiles = { ...this.viewedFiles, [filePath]: false };
        this.syncViewedFiles();
        this.scheduleSplitRowSync(fileEl);
      }

      this.activeFile = filePath;
      this.scrollSpyPausedUntil = Date.now() + 500;

      if (targetLine > 0) {
        let targetRow = null;
        const sideDiffs = fileEl.querySelectorAll('.d2h-file-side-diff');
        if (sideDiffs.length >= 2) {
          for (const pane of [sideDiffs[1], sideDiffs[0]]) {
            for (const el of pane.querySelectorAll('.d2h-code-side-linenumber')) {
              if (extractLineNumber(el) === targetLine) {
                targetRow = el.closest('tr');
                break;
              }
            }
            if (targetRow) break;
          }
        } else {
          for (const el of fileEl.querySelectorAll('.d2h-code-linenumber')) {
            if (extractLineNumber(el) === targetLine) {
              targetRow = el.closest('tr');
              break;
            }
          }
        }
        if (targetRow) {
          targetRow.scrollIntoView({ behavior: 'auto', block: 'center' });
          this.flashHighlight(targetRow);
          if (options.placeCursor) {
            const codeCtn = targetRow.querySelector('.d2h-code-line-ctn');
            if (codeCtn) {
              const clampedCol = typeof targetCol === 'number' && targetCol >= 0 ? targetCol : 0;
              this.setCodeCursor(targetRow, codeCtn, filePath, targetLine, clampedCol, {
                scrollIntoView: true,
                skipUrlSync: Boolean(this._restoringHistory || options.skipUrlSync)
              });
              requestAnimationFrame(() => {
                if (activeCodeCursorRow === targetRow && activeCodeCursorCtn === codeCtn) {
                  this.repositionCodeCursorMarker();
                }
              });
            }
          }
          return true;
        }
        return false;
      }

      this.clearCodeCursor();
      this.scrollElementBelowHeader(fileEl, 'auto');
      return true;
    },

    clearLspPendingPrefix() {
      this.lspPendingPrefix = '';
      if (this.lspPrefixTimer) {
        clearTimeout(this.lspPrefixTimer);
        this.lspPrefixTimer = null;
      }
    },

    setupKeyboardShortcuts() {
      if (this._shortcutsBound) return;
      this._shortcutsBound = true;
      window.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
          this.clearLspPendingPrefix();
          if (this.lspPopover.open) {
            e.preventDefault();
            this.closeLspPopover();
            return;
          }
          if (this.lspModalOpen) {
            e.preventDefault();
            this.closeLspModal();
            return;
          }
          if (this.shortcutsModalOpen) {
            e.preventDefault();
            this.shortcutsModalOpen = false;
            return;
          }
          if (this.agentModalOpen) {
            e.preventDefault();
            this.closeAgentModal();
            return;
          }
          if (this.sessionsModalOpen && !this.renamingSessionId) {
            e.preventDefault();
            this.closeSessionsModal();
            return;
          }
          if (this.feedbackModalOpen) {
            e.preventDefault();
            this.closeFeedbackModal();
            return;
          }
          if (this.commentsModalOpen && !this.editingCommentId) {
            e.preventDefault();
            this.closeCommentsModal();
            return;
          }
          if (document.activeElement && document.activeElement.classList.contains('sidebar-filter-input')) {
            document.activeElement.blur();
            return;
          }
          if (this.codeCursor) {
            e.preventDefault();
            this.clearCodeCursor({ syncUrl: true });
          }
          return;
        }

        const target = e.target;
        const tag = target ? target.tagName : '';
        if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || (target && target.isContentEditable)) {
          return;
        }

        if (e.ctrlKey && !e.metaKey && !e.altKey && (e.key === 'o' || e.key === 'O')) {
          if (!this.commentsModalOpen &&
              !this.shortcutsModalOpen &&
              !this.agentModalOpen &&
              !this.sessionsModalOpen &&
              !this.lspModalOpen) {
            e.preventDefault();
            this.clearLspPendingPrefix();
            this.closeLspPopover();
            if (e.shiftKey) {
              window.history.forward();
            } else {
              window.history.back();
            }
          }
          return;
        }

        if (e.ctrlKey || e.metaKey || e.altKey) return;
        if (e.key === 'Shift' || e.key === 'Control' || e.key === 'Alt' || e.key === 'Meta') return;

        if (this.lspPendingPrefix === 'g') {
          this.clearLspPendingPrefix();
          if (e.key === 'd') {
            e.preventDefault();
            this.triggerLspDefinitionFromCursor('definition', false);
            return;
          }
          if (e.key === 'P') {
            e.preventDefault();
            this.triggerLspDefinitionFromCursor('definition', true);
            return;
          }
          if (e.key === 'y' || e.key === 'D') {
            e.preventDefault();
            this.triggerLspDefinitionFromCursor('type-definition', false);
            return;
          }
        }

        switch (e.key) {
          case 'ArrowLeft':
          case 'ArrowRight':
          case 'ArrowUp':
          case 'ArrowDown':
            if (this.codeCursor &&
                !this.commentsModalOpen &&
                !this.shortcutsModalOpen &&
                !this.agentModalOpen &&
                !this.sessionsModalOpen &&
                !this.feedbackModalOpen &&
                !this.lspModalOpen) {
              if (this.moveCodeCursor(e.key)) {
                e.preventDefault();
              }
            }
            break;
          case 'g':
            this.lspPendingPrefix = 'g';
            if (this.lspPrefixTimer) clearTimeout(this.lspPrefixTimer);
            this.lspPrefixTimer = setTimeout(() => {
              this.lspPendingPrefix = '';
              this.lspPrefixTimer = null;
            }, 700);
            break;
          case 'K':
            e.preventDefault();
            this.triggerLspHoverFromCursor();
            break;
          case 'j':
            e.preventDefault();
            this.navigateFile(1);
            break;
          case 'k':
            e.preventDefault();
            this.navigateFile(-1);
            break;
          case 'v': {
            if (!this.activeFile) return;
            e.preventDefault();
            const wrapper = document.querySelector(`#diff-viewer [data-file-path="${CSS.escape(this.activeFile)}"]`) ||
              document.querySelector('#diff-viewer .d2h-file-wrapper');
            this.handleViewedToggle(this.activeFile, !this.isFileViewed(this.activeFile), wrapper);
            break;
          }
          case '/': {
            e.preventDefault();
            const focusFilter = () => {
              const inp = document.querySelector('.sidebar-filter-input');
              if (inp) {
                inp.focus();
                inp.select();
              }
            };
            if (!this.sidebarOpen) {
              this.sidebarOpen = true;
              this.userChangedSidebar = true;
              this.saveConfig();
              this.$nextTick(focusFilter);
            } else {
              focusFilter();
            }
            break;
          }
          case 'c':
            e.preventDefault();
            if (this.commentsModalOpen) this.closeCommentsModal();
            else this.openCommentsModal();
            break;
          case 'w':
            e.preventDefault();
            this.toggleWrapLines();
            break;
          case '?':
            e.preventDefault();
            this.shortcutsModalOpen = !this.shortcutsModalOpen;
            break;
        }
      });
    },

    setupDiffResizeObserver() {
      const container = document.getElementById('diff-viewer');
      if (!container || typeof ResizeObserver === 'undefined') return;
      this.diffResizeObserver = new ResizeObserver(() => {
        if (this.viewMode === 'side-by-side' && this.diffMode !== 'codebase') {
          this.scheduleSplitRowSync();
        }
        if (this.codeCursor) {
          this.repositionCodeCursorMarker();
        }
      });
      this.diffResizeObserver.observe(container);
    },

    setupHeaderObserver() {
      const header = document.querySelector('.top-header');
      if (!header) return;
      const updateHeight = () => {
        const h = header.getBoundingClientRect().height || header.offsetHeight;
        if (h > 0) {
          document.documentElement.style.setProperty('--top-header-height', `${h}px`);
        }
      };
      const scheduleUpdate = () => {
        updateHeight();
        requestAnimationFrame(updateHeight);
      };
      scheduleUpdate();
      window.addEventListener('resize', scheduleUpdate);
      if (typeof ResizeObserver !== 'undefined') {
        const ro = new ResizeObserver(updateHeight);
        ro.observe(header);
      }
    },

    showToast(message) {
      if (this.toastTimer) {
        clearTimeout(this.toastTimer);
      }
      this.toastMessage = message;
      this.toastVisible = true;
      this.toastTimer = setTimeout(() => {
        this.toastVisible = false;
        this.toastTimer = null;
      }, 3000);
    },

    async loadConfig() {
      try {
        const res = await fetch('/api/config');
        if (res.ok) {
          const cfg = await res.json();
          if (cfg.viewMode && !this.userChangedViewMode) this.viewMode = cfg.viewMode;
          if (cfg.diffMode && !this.userChangedDiffMode) this.diffMode = cfg.diffMode;
          if (typeof cfg.sidebarOpen === 'boolean' && !this.userChangedSidebar) this.sidebarOpen = cfg.sidebarOpen;
          if (typeof cfg.sidebarWidth === 'number' && cfg.sidebarWidth >= 160 && cfg.sidebarWidth <= 800) {
            this.sidebarWidth = cfg.sidebarWidth;
          }
          if (typeof cfg.contextLines === 'number' && cfg.contextLines > 0 && !this.userChangedContext) {
            this.contextLines = cfg.contextLines;
          }
          if (typeof cfg.wrapLines === 'boolean' && !this.userChangedWrap) {
            this.wrapLines = cfg.wrapLines;
          }
        }
      } catch (err) {
        console.error('Error loading config:', err);
      }
    },

    async saveConfig() {
      try {
        await fetch('/api/config', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            viewMode: this.viewMode,
            diffMode: this.diffMode,
            sidebarOpen: this.sidebarOpen,
            sidebarWidth: this.sidebarWidth,
            contextLines: Number(this.contextLines) || 3,
            wrapLines: this.wrapLines
          })
        });
      } catch (err) {
        console.error('Error saving config:', err);
      }
    },

    toggleWrapLines() {
      this.userChangedWrap = true;
      this.wrapLines = !this.wrapLines;
      this.saveConfig();
      this.scheduleSplitRowSync();
    },

    scheduleSplitRowSync(scopeEl = null) {
      if (this.splitSyncRaf !== null) {
        cancelAnimationFrame(this.splitSyncRaf);
        if (this.splitSyncScope !== scopeEl) {
          scopeEl = null;
        }
      }
      this.splitSyncScope = scopeEl;
      this.splitSyncRaf = requestAnimationFrame(() => {
        const target = this.splitSyncScope;
        this.splitSyncRaf = null;
        this.splitSyncScope = null;
        this.syncSplitRowHeights(target);
      });
    },

    syncSplitRowHeights(scopeEl = null) {
      const root = scopeEl || document;
      const containers = root.querySelectorAll('.d2h-files-diff');
      if (!containers.length) return;

      const skipClasses = [
        'inline-comment-row',
        'rendered-comment-row',
        'inline-comment-spacer-row',
        'composer-spacer-row',
        'rendered-comment-spacer-row',
        'inline-agent-qa-row',
        'inline-agent-qa-spacer-row'
      ];
      const hasSkipClass = (row) => skipClasses.some(cls => row.classList.contains(cls));
      const isCommentSpacer = (row) =>
        row.classList.contains('composer-spacer-row') ||
        row.classList.contains('rendered-comment-spacer-row') ||
        row.classList.contains('inline-comment-spacer-row') ||
        row.classList.contains('inline-agent-qa-spacer-row');

      containers.forEach(container => {
        if (container.classList.contains('d2h-d-none') || container.closest('.filter-hidden') || container.offsetParent === null) {
          return;
        }
        const panes = container.querySelectorAll('.d2h-file-side-diff');
        if (panes.length < 2) return;
        const leftRows = Array.from(panes[0].querySelectorAll('tbody > tr'));
        const rightRows = Array.from(panes[1].querySelectorAll('tbody > tr'));

        leftRows.forEach(r => { if (!isCommentSpacer(r)) r.style.height = ''; });
        rightRows.forEach(r => { if (!isCommentSpacer(r)) r.style.height = ''; });

        const pairCount = Math.min(leftRows.length, rightRows.length);
        const updates = [];
        for (let i = 0; i < pairCount; i++) {
          const lr = leftRows[i];
          const rr = rightRows[i];
          if (hasSkipClass(lr) || hasSkipClass(rr)) continue;
          const isStackedPair = lr.classList.contains('has-stacked-expanders') || rr.classList.contains('has-stacked-expanders');
          if (!this.wrapLines && !isStackedPair) continue;
          const lh = lr.getBoundingClientRect().height;
          const rh = rr.getBoundingClientRect().height;
          const maxH = Math.ceil(Math.max(lh, rh));
          if (maxH > 0 && Math.abs(lh - rh) > 0.5) {
            updates.push({ lr, rr, maxH });
          }
        }
        for (const u of updates) {
          u.lr.style.height = `${u.maxH}px`;
          u.rr.style.height = `${u.maxH}px`;
        }
      });
    },

    toggleSidebar() {
      this.userChangedSidebar = true;
      this.sidebarOpen = !this.sidebarOpen;
      this.saveConfig();
    },

    startSidebarResize() {
      this.isResizingSidebar = true;
      document.body.classList.add('resizing-sidebar');
      const onMouseMove = (moveEvent) => {
        if (!this.isResizingSidebar) return;
        const clamped = Math.min(800, Math.max(160, Math.round(moveEvent.clientX)));
        this.sidebarWidth = clamped;
      };
      const onMouseUp = () => {
        if (!this.isResizingSidebar) return;
        this.isResizingSidebar = false;
        document.body.classList.remove('resizing-sidebar');
        window.removeEventListener('mousemove', onMouseMove);
        window.removeEventListener('mouseup', onMouseUp);
        this.saveConfig();
      };
      window.addEventListener('mousemove', onMouseMove);
      window.addEventListener('mouseup', onMouseUp);
    },

    startModalResizeY(event, modalSelector, stateKey, minH = 440) {
      const modal = event.currentTarget && event.currentTarget.closest(modalSelector);
      if (!modal) return;
      this.resizingModalKey = stateKey;
      document.body.classList.add('resizing-vertical');
      const startY = event.clientY;
      const startHeight = modal.getBoundingClientRect().height;
      const maxHeight = Math.max(300, Math.min(Math.floor(window.innerHeight * 0.92), window.innerHeight - 24));
      const minHeight = Math.min(minH, maxHeight);
      const onMouseMove = (moveEvent) => {
        if (this.resizingModalKey !== stateKey) return;
        const deltaY = moveEvent.clientY - startY;
        const nextHeight = Math.round(Math.min(maxHeight, Math.max(minHeight, startHeight + deltaY * 2)));
        this[stateKey] = nextHeight;
      };
      const onMouseUp = () => {
        if (this.resizingModalKey !== stateKey) return;
        this.resizingModalKey = '';
        document.body.classList.remove('resizing-vertical');
        window.removeEventListener('mousemove', onMouseMove);
        window.removeEventListener('mouseup', onMouseUp);
      };
      window.addEventListener('mousemove', onMouseMove);
      window.addEventListener('mouseup', onMouseUp);
    },

    startAgentSessionsResize(event) {
      const bar = event.currentTarget && event.currentTarget.closest('.agent-sessions-bar');
      const list = bar && bar.querySelector('.agent-sessions-list');
      if (!list) return;
      this.isResizingAgentSessions = true;
      document.body.classList.add('resizing-vertical');
      const startY = event.clientY;
      const startHeight = list.getBoundingClientRect().height;
      const modal = bar.closest('.agent-modal');
      const modalHeight = modal ? modal.getBoundingClientRect().height : window.innerHeight;
      const maxHeight = Math.max(120, Math.min(460, Math.floor(modalHeight * 0.52)));
      const minHeight = 56;
      const onMouseMove = (moveEvent) => {
        if (!this.isResizingAgentSessions) return;
        const deltaY = moveEvent.clientY - startY;
        const nextHeight = Math.round(Math.min(maxHeight, Math.max(minHeight, startHeight + deltaY)));
        this.agentSessionsListHeight = nextHeight;
      };
      const onMouseUp = () => {
        if (!this.isResizingAgentSessions) return;
        this.isResizingAgentSessions = false;
        document.body.classList.remove('resizing-vertical');
        window.removeEventListener('mousemove', onMouseMove);
        window.removeEventListener('mouseup', onMouseUp);
      };
      window.addEventListener('mousemove', onMouseMove);
      window.addEventListener('mouseup', onMouseUp);
    },

    buildTree() {
      const root = { path: '', childrenDirs: new Map(), files: [] };
      this.filesList.forEach(f => {
        const parts = f.path.split('/');
        let curr = root;
        for (let i = 0; i < parts.length - 1; i++) {
          const dirName = parts[i];
          const dirPath = parts.slice(0, i + 1).join('/');
          if (!curr.childrenDirs.has(dirName)) {
            curr.childrenDirs.set(dirName, {
              name: dirName,
              path: dirPath,
              childrenDirs: new Map(),
              files: []
            });
          }
          curr = curr.childrenDirs.get(dirName);
        }
        curr.files.push(f);
      });

      const existingExpanded = new Map();
      if (this.treeNodes) {
        for (const node of this.treeNodes) {
          if (node.isFolder) existingExpanded.set(node.path, node.expanded);
        }
      }

      const nodes = [];
      function traverse(dir, depth) {
        const dirNames = Array.from(dir.childrenDirs.keys()).sort();
        for (const dName of dirNames) {
          const childDir = dir.childrenDirs.get(dName);
          const isExpanded = existingExpanded.has(childDir.path) ? existingExpanded.get(childDir.path) : true;
          nodes.push({
            id: 'dir:' + childDir.path,
            name: childDir.name,
            path: childDir.path,
            isFolder: true,
            depth: depth,
            expanded: isExpanded
          });
          traverse(childDir, depth + 1);
        }
        dir.files.sort((a, b) => a.name.localeCompare(b.name));
        for (const file of dir.files) {
          nodes.push({
            id: 'file:' + file.path,
            name: file.name,
            path: file.path,
            isFolder: false,
            depth: depth,
            status: file.status,
            addedLines: file.addedLines,
            deletedLines: file.deletedLines,
            lineCount: file.lineCount || 0,
            isBinary: Boolean(file.isBinary)
          });
        }
      }

      traverse(root, 0);
      this.treeNodes = nodes;
    },

    compileFileFilterMatcher() {
      const raw = (this.fileFilter || '').trim();
      if (!raw) {
        return { active: false, error: '', test: () => true };
      }
      if (this.fileFilterRegex) {
        try {
          let pattern = raw;
          let flags = 'i';
          const literalMatch = raw.match(/^\/(.+)\/([a-z]*)$/i);
          if (literalMatch) {
            pattern = literalMatch[1];
            flags = literalMatch[2].replace(/[gy]/g, '');
          }
          const re = new RegExp(pattern, flags);
          return { active: true, error: '', test: (p) => re.test(p) };
        } catch (err) {
          return { active: false, error: `Invalid regex: ${err.message}`, test: () => true };
        }
      }
      const query = raw.toLowerCase();
      return { active: true, error: '', test: (p) => p.toLowerCase().includes(query) };
    },

    updateFileFilter() {
      const matcher = this.compileFileFilterMatcher();
      this.fileFilterError = matcher.error;
      this.applyDiffFileFilter(matcher);
    },

    toggleFileFilterRegex() {
      this.fileFilterRegex = !this.fileFilterRegex;
      this.updateFileFilter();
    },

    setFileFilterExclude(exclude) {
      this.fileFilterExclude = Boolean(exclude);
      this.updateFileFilter();
    },

    clearFileFilter() {
      this.fileFilter = '';
      this.updateFileFilter();
    },

    applyDiffFileFilter(matcher = null) {
      if (this.diffMode === 'codebase') return;
      const m = matcher || this.compileFileFilterMatcher();
      const wrappers = document.querySelectorAll('#diff-viewer .d2h-file-wrapper');
      wrappers.forEach(el => {
        const filePath = el.getAttribute('data-file-path') || el.querySelector('.d2h-file-name')?.textContent?.trim() || '';
        const visible = !m.active ? true : (this.fileFilterExclude ? !m.test(filePath) : m.test(filePath));
        el.classList.toggle('filter-hidden', !visible);
      });
      this.scheduleSplitRowSync();
    },

    get matchedFilesCount() {
      const m = this.compileFileFilterMatcher();
      if (!m.active) return this.filesList.length;
      let count = 0;
      for (const n of this.treeNodes) {
        if (n.isFolder) continue;
        const matches = m.test(n.path);
        const keep = this.fileFilterExclude ? !matches : matches;
        if (keep) count++;
      }
      return count;
    },

    get visibleTreeItems() {
      const m = this.compileFileFilterMatcher();
      if (!m.active) {
        const collapsed = new Set(this.treeNodes.filter(n => n.isFolder && !n.expanded).map(n => n.path));
        return this.treeNodes.filter(n => {
          const parts = n.path.split('/');
          let prefix = parts[0];
          for (let i = 0; i < parts.length - 1; i++) {
            if (collapsed.has(prefix)) return false;
            prefix += '/' + parts[i + 1];
          }
          return true;
        });
      }

      const matchingFilePaths = new Set();
      const neededDirPaths = new Set();

      for (const n of this.treeNodes) {
        if (n.isFolder) continue;
        const matches = m.test(n.path);
        const keep = this.fileFilterExclude ? !matches : matches;
        if (keep) {
          matchingFilePaths.add(n.path);
          const parts = n.path.split('/');
          let prefix = parts[0];
          for (let i = 0; i < parts.length - 1; i++) {
            neededDirPaths.add(prefix);
            prefix += '/' + parts[i + 1];
          }
        }
      }

      return this.treeNodes.filter(n => {
        if (n.isFolder) return neededDirPaths.has(n.path);
        return matchingFilePaths.has(n.path);
      });
    },

    toggleFolder(node) {
      node.expanded = !node.expanded;
    },

    get allFoldersExpanded() {
      const folders = this.treeNodes.filter(n => n.isFolder);
      if (!folders.length) return true;
      return folders.every(f => f.expanded);
    },

    toggleAllFolders() {
      const target = !this.allFoldersExpanded;
      this.treeNodes.forEach(n => {
        if (n.isFolder) n.expanded = target;
      });
    },

    scrollElementBelowHeader(el, behavior = 'instant') {
      if (!el) return;
      const header = document.querySelector('.top-header');
      const headerH = header ? header.getBoundingClientRect().height : 57;
      const targetTop = Math.max(0, Math.round(el.getBoundingClientRect().top + window.scrollY - headerH - 12));
      window.scrollTo({ top: targetTop, behavior });
    },

    applyFileCollapsedState(fileEl, collapsed) {
      if (!fileEl) return;
      fileEl.classList.toggle('is-viewed', collapsed);
      const label = fileEl.querySelector('.d2h-file-collapse');
      const input = fileEl.querySelector('.d2h-file-collapse-input');
      if (label) label.classList.toggle('d2h-selected', collapsed);
      if (input) input.checked = collapsed;
      const bodyTargets = fileEl.querySelectorAll('.d2h-file-diff, .d2h-files-diff, .file-level-comments-container');
      bodyTargets.forEach(el => el.classList.toggle('d2h-d-none', collapsed));
    },

    async handleViewedToggle(filePath, isViewed, fileEl) {
      this.viewedFiles = { ...this.viewedFiles, [filePath]: isViewed };

      if (this.diffMode === 'codebase') {
        if (fileEl) {
          const label = fileEl.querySelector('.d2h-file-collapse');
          const input = fileEl.querySelector('.d2h-file-collapse-input');
          if (label) label.classList.toggle('d2h-selected', isViewed);
          if (input) input.checked = isViewed;
        }
        this.syncViewedFiles();
        if (isViewed) {
          const paths = this.visibleFilePaths;
          const idx = paths.indexOf(filePath);
          if (idx >= 0 && idx + 1 < paths.length) {
            await this.openCodebaseFile(paths[idx + 1]);
            this.syncHistoryState('push', { file: paths[idx + 1], line: 0, col: 0 });
          } else if (paths.length > 0 && paths.every(p => this.isFileViewed(p))) {
            this.showToast('All files reviewed!');
          }
        }
        return;
      }

      this.scrollSpyPausedUntil = Date.now() + 350;
      this.applyFileCollapsedState(fileEl, isViewed);

      if (isViewed) {
        const visibleWrappers = Array.from(document.querySelectorAll('#diff-viewer .d2h-file-wrapper:not(.filter-hidden)'));
        const idx = visibleWrappers.indexOf(fileEl);
        const nextWrapper = (idx >= 0 && idx + 1 < visibleWrappers.length) ? visibleWrappers[idx + 1] : null;
        if (nextWrapper) {
          const nextPath = nextWrapper.getAttribute('data-file-path') || '';
          if (nextWrapper.classList.contains('is-viewed') || nextWrapper.querySelector('.d2h-d-none')) {
            this.applyFileCollapsedState(nextWrapper, false);
            if (nextPath) {
              this.viewedFiles = { ...this.viewedFiles, [nextPath]: false };
            }
          }
          this.scheduleSplitRowSync(nextWrapper);
          this.scrollElementBelowHeader(nextWrapper, 'instant');
          if (nextPath) this.activeFile = nextPath;
        } else {
          this.scrollElementBelowHeader(fileEl, 'instant');
          if (visibleWrappers.length > 0 && visibleWrappers.every(w => w.classList.contains('is-viewed'))) {
            this.showToast('All files reviewed!');
          }
        }
      } else {
        this.scheduleSplitRowSync(fileEl);
        this.scrollElementBelowHeader(fileEl, 'instant');
        this.activeFile = filePath;
      }
      this.syncViewedFiles();
    },

    async scrollToFile(filePath, options = {}) {
      if (!options.skipHistory && this.codeCursor && this.codeCursor.file && this.codeCursor.line > 0) {
        this.syncHistoryState('replace');
      }
      this.activeFile = filePath;
      if (this.diffMode === 'codebase') {
        await this.openCodebaseFile(filePath);
        if (!options.skipHistory) {
          this.syncHistoryState('push', { file: filePath, line: 0, col: 0 });
        }
        return;
      }
      const target = document.querySelector(`[data-file-path="${CSS.escape(filePath)}"]`);
      if (target) {
        if (target.classList.contains('is-viewed') || target.querySelector('.d2h-d-none')) {
          this.applyFileCollapsedState(target, false);
          this.viewedFiles = { ...this.viewedFiles, [filePath]: false };
          this.syncViewedFiles();
          this.scheduleSplitRowSync(target);
        }
        this.scrollSpyPausedUntil = Date.now() + 450;
        this.scrollElementBelowHeader(target, 'smooth');
      }
      if (!options.skipHistory) {
        this.syncHistoryState('push', { file: filePath, line: 0, col: 0 });
      }
    },

    setupScrollSpy() {
      if (this.scrollObserver) {
        this.scrollObserver.disconnect();
      }
      const wrappers = document.querySelectorAll('.d2h-file-wrapper');
      if (!wrappers.length || typeof IntersectionObserver === 'undefined') return;

      const callback = (entries) => {
        if (Date.now() < this.scrollSpyPausedUntil) return;
        for (const entry of entries) {
          if (entry.target.classList.contains('filter-hidden')) continue;
          if (entry.isIntersecting) {
            const filePath = entry.target.getAttribute('data-file-path');
            if (filePath) {
              this.activeFile = filePath;
            }
          }
        }
      };

      this.scrollObserver = new IntersectionObserver(callback, {
        rootMargin: '-70px 0px -70% 0px',
        threshold: 0
      });

      wrappers.forEach(w => this.scrollObserver.observe(w));
    },

    getStatusLabel(status) {
      switch (status) {
        case 'A': return 'Added';
        case 'D': return 'Deleted';
        case 'R': return 'Renamed';
        case 'M': return 'Modified';
        default: return status;
      }
    },

    getFileCommentsCount(filePath) {
      if (!this.comments || !this.comments.length) return 0;
      return this.comments.filter(c => c.filePath === filePath).length;
    },

    updatePageTitle() {
      document.title = this.projectName
        ? `${this.projectName} — Local Code Review`
        : 'Local Code Review';
    },

    async loadStatus() {
      try {
        const res = await fetch('/api/status');
        const data = await res.json();
        this.branch = data.branch || 'HEAD';
        this.repoRoot = data.repoRoot || '';
        this.projectName = data.projectName || computeProjectName(this.repoRoot);
        this.updatePageTitle();
        if (data.ref && !this._urlSetRef) {
          this.ref = data.ref;
        }
        if (data.mode && !this.userChangedDiffMode) {
          this.diffMode = data.mode;
        }
      } catch (err) {
        console.error('Error fetching status:', err);
      }
    },

    async loadComments() {
      try {
        const res = await fetch('/api/comments');
        this.comments = await res.json();
      } catch (err) {
        console.error('Error fetching comments:', err);
      }
    },

    async loadDiff() {
      if (this.diffMode === 'codebase') {
        this.diffError = '';
        return await this.loadCodebaseFiles();
      }
      const reqId = ++this.loadRequestId;
      this.codebaseFile = null;
      this.codebaseTotalLines = 0;
      this.diffError = '';
      this.loading = true;
      try {
        const refParam = this.ref ? `&ref=${encodeURIComponent(this.ref.trim())}` : '&ref=';
        const res = await fetch(`/api/diff?mode=${this.diffMode}&context=${this.contextLines}${refParam}`);
        const data = await res.json();
        if (reqId !== this.loadRequestId) return;
        if (!res.ok || data.error) {
          this.diffError = data.error || `Failed to load git diff (HTTP ${res.status})`;
          this.diffText = '';
          this.filesList = [];
          this.treeNodes = [];
          this.empty = false;
          this.renderDiffError();
          return;
        }
        this.diffText = data.diff || '';
        this.fileTotalLines = data.fileLines || {};
        this.empty = !this.diffText.trim();
        this.renderDiff();
      } catch (err) {
        if (reqId !== this.loadRequestId) return;
        console.error('Error fetching diff:', err);
        this.diffError = err?.message || 'Failed to load git diff';
        this.diffText = '';
        this.filesList = [];
        this.treeNodes = [];
        this.empty = false;
        this.renderDiffError();
      } finally {
        if (reqId === this.loadRequestId) {
          this.loading = false;
        }
      }
    },

    renderDiffError() {
      const container = document.getElementById('diff-viewer');
      if (!container) return;
      container.innerHTML = `
        <div class="error-state">
          <h2>Failed to load git diff</h2>
          <pre class="error-state-detail">${escapeHtml(this.diffError)}</pre>
          <div class="error-state-actions">
            ${this.ref ? '<button type="button" class="btn btn-primary btn-sm clear-ref-error-btn">Clear ref</button>' : ''}
            <button type="button" class="btn btn-secondary btn-sm retry-diff-btn">Retry</button>
          </div>
        </div>
      `;
      const clearBtn = container.querySelector('.clear-ref-error-btn');
      if (clearBtn) {
        clearBtn.addEventListener('click', async () => {
          this.ref = '';
          await this.loadDiff();
          this.syncHistoryState('push', { ref: '', file: this.activeFile, line: 0, col: 0 });
        });
      }
      const retryBtn = container.querySelector('.retry-diff-btn');
      if (retryBtn) {
        retryBtn.addEventListener('click', () => {
          this.loadDiff();
        });
      }
    },

    async navigateFile(delta) {
      const paths = this.visibleFilePaths;
      if (!paths.length) return;
      const idx = paths.indexOf(this.activeFile);
      let nextIdx = idx < 0 ? 0 : idx + delta;
      if (nextIdx < 0) nextIdx = 0;
      if (nextIdx >= paths.length) nextIdx = paths.length - 1;
      if (idx >= 0 && nextIdx === idx) return;
      await this.scrollToFile(paths[nextIdx]);
    },

    ensureHljs() {
      if (this.hljs) return this.hljs;
      if (typeof Diff2HtmlUI !== 'undefined') {
        try {
          const ui = new Diff2HtmlUI(document.createElement('div'), '', { highlight: true });
          if (ui && ui.hljs) {
            registerGenericCodeGrammar(ui.hljs);
            this.hljs = ui.hljs;
            return this.hljs;
          }
        } catch (err) {
          console.error('Error initializing hljs:', err);
        }
      }
      if (typeof window !== 'undefined' && window.hljs) {
        registerGenericCodeGrammar(window.hljs);
        this.hljs = window.hljs;
      }
      return this.hljs;
    },

    async loadCodebaseFiles(options = {}) {
      const reqId = ++this.loadRequestId;
      this.loading = true;
      try {
        const res = await fetch('/api/codebase/files');
        const data = await res.json();
        if (reqId !== this.loadRequestId) return;
        const files = Array.isArray(data.files) ? data.files : [];
        const fileLines = data.fileLines || {};
        const binaryFiles = data.binaryFiles || {};
        this.diffText = '';
        this.fileTotalLines = fileLines;
        this.codebaseTotalLines = typeof data.totalLines === 'number' ? data.totalLines : 0;
        this.filesList = files.map(filePath => ({
          path: filePath,
          name: filePath.split('/').pop(),
          status: '',
          addedLines: 0,
          deletedLines: 0,
          lineCount: fileLines[filePath] || 0,
          isBinary: Boolean(binaryFiles[filePath])
        }));
        this.buildTree();
        this.empty = files.length === 0;

        if (this.empty) {
          this.codebaseFile = null;
          this.activeFile = '';
          const container = document.getElementById('diff-viewer');
          if (container) {
            container.innerHTML = `
              <div class="empty-state">
                <h2>No files found</h2>
                <p>No repository source files were returned for this directory.</p>
              </div>
            `;
          }
          return;
        }

        let target = options.targetFile && files.includes(options.targetFile) ? options.targetFile : '';
        if (!target && this.activeFile && files.includes(this.activeFile) && !binaryFiles[this.activeFile]) {
          target = this.activeFile;
        }
        if (!target) {
          const firstTreeFile = this.treeNodes.find(n => !n.isFolder && !n.isBinary) || this.treeNodes.find(n => !n.isFolder);
          target = firstTreeFile ? firstTreeFile.path : files[0];
        }
        const targetLine = (target === options.targetFile && options.targetLine > 0) ? options.targetLine : 0;
        const openOpts = targetLine > 0
          ? {
              placeCursor: Boolean(options.placeCursor),
              targetCharacter: options.targetCharacter || 0,
              skipUrlSync: Boolean(options.skipUrlSync)
            }
          : {};
        await this.openCodebaseFile(target, targetLine, openOpts);
      } catch (err) {
        if (reqId !== this.loadRequestId) return;
        console.error('Error fetching codebase files:', err);
        this.empty = true;
      } finally {
        if (reqId === this.loadRequestId) {
          this.loading = false;
        }
      }
    },

    focusCodebaseLine(filePath, targetLine, options = {}) {
      const rows = document.querySelectorAll('.codebase-line-row');
      if (!rows.length) return false;
      let targetRow = null;
      let resolvedLine = targetLine;
      if (targetLine === -1) {
        targetRow = rows[rows.length - 1];
        const num = targetRow.querySelector('.line-num2');
        resolvedLine = num ? parseInt(num.textContent.trim(), 10) : 0;
      } else if (targetLine > 0) {
        for (const row of rows) {
          const num = row.querySelector('.line-num2');
          if (num && parseInt(num.textContent.trim(), 10) === targetLine) {
            targetRow = row;
            break;
          }
        }
      }
      if (!targetRow || resolvedLine <= 0) return false;
      targetRow.scrollIntoView({ behavior: options && options.placeCursor ? 'auto' : 'smooth', block: 'center' });
      if (!options.noFlash) {
        this.flashHighlight(targetRow);
      }
      if (options && options.placeCursor) {
        const codeCtn = targetRow.querySelector('.d2h-code-line-ctn');
        if (codeCtn) {
          const targetChar = typeof options.targetCharacter === 'number' && options.targetCharacter >= 0 ? options.targetCharacter : 0;
          this.setCodeCursor(targetRow, codeCtn, filePath, resolvedLine, targetChar, {
            scrollIntoView: true,
            preserveDesiredCol: Boolean(options.preserveDesiredCol),
            skipUrlSync: Boolean(this._restoringHistory || options.skipUrlSync)
          });
          requestAnimationFrame(() => {
            if (activeCodeCursorRow === targetRow && activeCodeCursorCtn === codeCtn) {
              this.repositionCodeCursorMarker();
            }
          });
        }
      }
      return true;
    },

    async openCodebaseFile(filePath, targetLine = 0, options = {}) {
      if (!filePath) return;
      const savedDesiredCol = options && options.preserveDesiredCol ? this.codeCursorDesiredCol : null;
      try {
        const res = await fetch(`/api/codebase/file?path=${encodeURIComponent(filePath)}`);
        if (!res.ok) {
          this.showToast(`Failed to load ${filePath}`);
          return;
        }
        const data = await res.json();
        this.activeFile = filePath;
        this.codebaseFile = data;
        this.fileTotalLines[filePath] = data.totalLines || 0;
        this.renderCodebaseFile(data);
        if (savedDesiredCol !== null) {
          this.codeCursorDesiredCol = savedDesiredCol;
        }
        if (targetLine > 0 || targetLine === -1) {
          this.focusCodebaseLine(filePath, targetLine, options);
        } else {
          window.scrollTo({ top: 0, behavior: 'instant' });
        }
      } catch (err) {
        console.error('Error loading codebase file:', err);
        this.showToast(`Failed to load ${filePath}`);
      }
    },

    flashHighlight(el) {
      if (!el) return;
      el.classList.remove('line-jump-highlight');
      void el.offsetWidth;
      el.classList.add('line-jump-highlight');
      setTimeout(() => {
        el.classList.remove('line-jump-highlight');
      }, 1900);
    },

    renderCodebaseFile(fileData) {
      const container = document.getElementById('diff-viewer');
      if (!container) return;

      this.clearCodeCursor();
      if (this.scrollObserver) {
        this.scrollObserver.disconnect();
      }
      this.ensureHljs();

      const filePath = fileData.path || '';
      const totalLines = fileData.totalLines || 0;
      const countLabel = fileData.binary ? 'Binary file' : `${totalLines} lines`;

      let bodyHtml = '';
      if (fileData.binary) {
        bodyHtml = `
          <div class="codebase-binary-notice">
            Binary file cannot be displayed as source code. Use <strong>Comment on file</strong> above or <strong>Architecture &amp; General Notes</strong> to record feedback.
          </div>
        `;
      } else if (!fileData.lines || fileData.lines.length === 0) {
        bodyHtml = `
          <div class="codebase-binary-notice">
            Empty file (0 lines).
          </div>
        `;
      } else {
        const rowsHtml = fileData.lines.map(line => {
          const codeHtml = this.highlightCode(filePath, line.content);
          return `
            <tr class="codebase-line-row">
              <td class="d2h-code-linenumber d2h-cntx codebase-linenumber">
                <div class="line-num2">${line.lineNumber}</div>
              </td>
              <td class="d2h-cntx">
                <div class="d2h-code-line codebase-code-line">
                  <span class="d2h-code-line-ctn hljs">${codeHtml}</span>
                </div>
              </td>
            </tr>
          `;
        }).join('');

        bodyHtml = `
          <div class="d2h-file-diff">
            <div class="d2h-code-wrapper">
              <table class="d2h-diff-table">
                <tbody class="d2h-diff-tbody">${rowsHtml}</tbody>
              </table>
            </div>
          </div>
        `;
      }

      const paths = this.visibleFilePaths;
      const idx = paths.indexOf(filePath);
      const hasPrev = idx > 0;
      const hasNext = idx >= 0 && idx + 1 < paths.length;

      container.innerHTML = `
        <div class="d2h-wrapper">
          <div class="d2h-file-wrapper">
            <div class="d2h-file-header">
              <span class="d2h-file-name-wrapper">
                <span class="d2h-file-name">${escapeHtml(filePath)}</span>
                <span class="d2h-tag">${escapeHtml(countLabel)}</span>
              </span>
              <div class="file-header-actions">
                <button type="button" class="btn btn-secondary file-nav-btn codebase-prev-btn" ${hasPrev ? '' : 'disabled'} title="Previous file (k)">Prev</button>
                <button type="button" class="btn btn-secondary file-nav-btn codebase-next-btn" ${hasNext ? '' : 'disabled'} title="Next file (j)">Next</button>
                <label class="d2h-file-collapse">
                  <input class="d2h-file-collapse-input" type="checkbox" name="viewed" value="viewed">
                  <span>Viewed</span>
                </label>
              </div>
            </div>
            ${bodyHtml}
          </div>
        </div>
      `;

      const prevBtn = container.querySelector('.codebase-prev-btn');
      const nextBtn = container.querySelector('.codebase-next-btn');
      if (prevBtn) prevBtn.addEventListener('click', (e) => { e.stopPropagation(); this.navigateFile(-1); });
      if (nextBtn) nextBtn.addEventListener('click', (e) => { e.stopPropagation(); this.navigateFile(1); });

      this.attachLineListeners();
      this.renderExistingComments();
      const diffContent = document.querySelector('.diff-content');
      if (diffContent) diffContent.scrollTop = 0;
    },

    openGeneralComposer() {
      this.generalComposerOpen = true;
      this.$nextTick(() => {
        if (this.$refs.generalTextarea) {
          this.$refs.generalTextarea.focus();
        }
      });
    },

    async submitGeneralComment() {
      const text = (this.generalDraft || '').trim();
      if (!text) return;
      await this.addComment('', 0, text);
      this.generalDraft = '';
      this.generalComposerOpen = false;
    },

    async applyRef() {
      if (this.codeCursor && this.codeCursor.file && this.codeCursor.line > 0) {
        this.syncHistoryState('replace');
      }
      this.ref = this.ref.trim();
      this.viewedFiles = {};
      this.syncViewedFiles();
      await this.loadDiff();
      this.syncHistoryState('push', { file: this.activeFile, line: 0, col: 0 });
    },

    switchView(mode) {
      this.userChangedViewMode = true;
      this.viewMode = mode;
      this.saveConfig();
      this.renderDiff();
    },

    async switchDiffMode(mode) {
      if (this.codeCursor && this.codeCursor.file && this.codeCursor.line > 0) {
        this.syncHistoryState('replace');
      }
      this.userChangedDiffMode = true;
      this.diffMode = mode;
      this.viewedFiles = {};
      this.syncViewedFiles();
      this.saveConfig();
      await this.loadDiff();
      this.syncHistoryState('push', { file: this.activeFile, line: 0, col: 0 });
    },

    switchContextLines(lines) {
      this.userChangedContext = true;
      this.contextLines = parseInt(lines, 10) || 3;
      this.saveConfig();
      this.loadDiff();
    },

    renderDiff() {
      const container = document.getElementById('diff-viewer');
      if (!container) return;

      this.clearCodeCursor();
      if (this.empty) {
        this.filesList = [];
        this.treeNodes = [];
        container.innerHTML = `
          <div class="empty-state">
            <h2>No changes detected</h2>
            <p>Your working tree is clean. Modify some files or switch the diff mode in the top bar.</p>
          </div>
        `;
        return;
      }

      if (typeof Diff2HtmlUI !== 'undefined') {
        const diff2htmlUi = new Diff2HtmlUI(container, this.diffText, {
          drawFileList: false,
          matching: 'none',
          outputFormat: this.viewMode,
          highlight: true,
          fileContentToggle: false
        });
        registerGenericCodeGrammar(diff2htmlUi.hljs);
        this.hljs = diff2htmlUi.hljs;
        diff2htmlUi.draw();
      } else if (typeof Diff2Html !== 'undefined') {
        const diffHtml = Diff2Html.html(this.diffText, {
          drawFileList: false,
          matching: 'none',
          outputFormat: this.viewMode
        });
        container.innerHTML = diffHtml;
      }

      let parsedFiles = [];
      if (typeof Diff2Html !== 'undefined' && typeof Diff2Html.parse === 'function') {
        try {
          parsedFiles = Diff2Html.parse(this.diffText);
        } catch (e) {
          console.error('Error parsing diff with Diff2Html:', e);
        }
      }

      if (parsedFiles.length > 0) {
        this.filesList = parsedFiles.map(f => {
          const filePath = (f.newName && f.newName !== '/dev/null' && f.newName !== 'dev/null') ? f.newName : f.oldName;
          let status = 'M';
          if (f.isNew) status = 'A';
          else if (f.isDeleted) status = 'D';
          else if (f.isRename) status = 'R';
          return {
            path: filePath,
            name: filePath.split('/').pop(),
            status: status,
            addedLines: f.addedLines || 0,
            deletedLines: f.deletedLines || 0
          };
        });
      } else {
        const wrappers = container.querySelectorAll('.d2h-file-wrapper');
        this.filesList = Array.from(wrappers).map(el => {
          const nameEl = el.querySelector('.d2h-file-name');
          const filePath = nameEl ? nameEl.textContent.trim() : 'unknown';
          let status = 'M';
          if (el.querySelector('.d2h-added-tag')) status = 'A';
          else if (el.querySelector('.d2h-deleted-tag')) status = 'D';
          else if (el.querySelector('.d2h-moved-tag')) status = 'R';
          const added = el.querySelectorAll('.d2h-ins').length;
          const deleted = el.querySelectorAll('.d2h-del').length;
          return {
            path: filePath,
            name: filePath.split('/').pop(),
            status: status,
            addedLines: added,
            deletedLines: deleted
          };
        });
      }
      this.buildTree();
      this.orderDiffWrappers();
      if (!this.filesList.some(f => f.path === this.activeFile)) {
        this.activeFile = this.filesList[0]?.path || '';
      }

      this.attachLineListeners();
      this.attachHunkExpanders();
      this.renderExistingComments();
      this.applyDiffFileFilter();
      this.setupScrollSpy();
      this.scheduleSplitRowSync();
    },

    orderDiffWrappers() {
      const d2hWrapper = document.querySelector('.d2h-wrapper') || document.getElementById('diff-viewer');
      if (!d2hWrapper) return;

      const treeFilePaths = this.treeNodes.filter(n => !n.isFolder).map(n => n.path);
      const wrappers = Array.from(d2hWrapper.querySelectorAll('.d2h-file-wrapper'));
      if (!wrappers.length) return;

      const wrapperMap = new Map();
      wrappers.forEach(w => {
        const nameEl = w.querySelector('.d2h-file-name');
        const path = nameEl ? nameEl.textContent.trim() : '';
        if (path) {
          w.setAttribute('data-file-path', path);
          w.id = 'diff-file-' + encodeURIComponent(path);
          wrapperMap.set(path, w);
        }
      });

      const parent = wrappers[0]?.parentNode;
      if (!parent) return;

      treeFilePaths.forEach(path => {
        const w = wrapperMap.get(path);
        if (w) {
          parent.appendChild(w);
        }
      });

      const fileMap = new Map(this.filesList.map(f => [f.path, f]));
      this.filesList = treeFilePaths.map(p => fileMap.get(p)).filter(Boolean);
    },

    async getFileTotalLines(filePath) {
      if (this.fileTotalLines && typeof this.fileTotalLines[filePath] === 'number') {
        return this.fileTotalLines[filePath];
      }
      try {
        const res = await fetch(`/api/context?file=${encodeURIComponent(filePath)}`);
        if (res.ok) {
          const data = await res.json();
          const count = data.totalLines || 0;
          this.fileTotalLines = this.fileTotalLines || {};
          this.fileTotalLines[filePath] = count;
          return count;
        }
      } catch (err) {
        console.error('Error fetching file total lines:', err);
      }
      return 0;
    },

    async attachHunkExpanders() {
      const EXPAND_STEP = 6;
      const fileWrappers = document.querySelectorAll('.d2h-file-wrapper');

      for (const fileEl of Array.from(fileWrappers)) {
        const fileNameEl = fileEl.querySelector('.d2h-file-name');
        if (!fileNameEl) continue;
        const filePath = fileNameEl.textContent.trim();
        if (!filePath) continue;

        const isSplit = !!fileEl.querySelector('.d2h-files-diff');
        const totalLines = await this.getFileTotalLines(filePath);

        if (!isSplit) {
          this.attachUnifiedHunkExpanders(fileEl, filePath, totalLines, EXPAND_STEP);
        } else {
          this.attachSplitHunkExpanders(fileEl, filePath, totalLines, EXPAND_STEP);
        }
      }
    },

    attachUnifiedHunkExpanders(fileEl, filePath, totalLines, step) {
      const tbody = fileEl.querySelector('table.d2h-diff-table tbody');
      if (!tbody) return;

      const hunkRows = Array.from(tbody.querySelectorAll('tr')).filter(r => r.querySelector('td.d2h-code-linenumber.d2h-info'));

      hunkRows.forEach((infoRow) => {
        const gutterCell = infoRow.querySelector('td.d2h-code-linenumber.d2h-info');
        const codeLineEl = infoRow.querySelector('.d2h-code-line');
        if (!gutterCell || !codeLineEl) return;

        const headerText = codeLineEl.textContent.trim();
        const match = headerText.match(/^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@(.*)$/);
        if (!match) return;

        let oldStart = parseInt(match[1], 10);
        let oldCount = match[2] !== undefined ? parseInt(match[2], 10) : 1;
        let newStart = parseInt(match[3], 10);
        let newCount = match[4] !== undefined ? parseInt(match[4], 10) : 1;
        const suffix = match[5] || '';

        let prevNew = 0;
        let prevOld = 0;
        let hasAboveHunk = false;

        const prevRow = infoRow.previousElementSibling;
        if (prevRow) {
          const num2El = prevRow.querySelector('.line-num2');
          const num1El = prevRow.querySelector('.line-num1');
          if (num2El && num2El.textContent.trim()) {
            const p2 = parseInt(num2El.textContent.trim(), 10);
            if (!isNaN(p2)) {
              prevNew = p2;
              hasAboveHunk = true;
            }
          }
          if (num1El && num1El.textContent.trim()) {
            const p1 = parseInt(num1El.textContent.trim(), 10);
            if (!isNaN(p1)) prevOld = p1;
          }
        }

        let gapStartNew = hasAboveHunk ? prevNew + 1 : 1;
        let gapEndNew = newStart - 1;
        let gapStartOld = hasAboveHunk ? (prevOld > 0 ? prevOld + 1 : 1) : 1;
        let gapEndOld = oldStart - 1;

        if (gapStartNew > gapEndNew) return;

        gutterCell.innerHTML = '';
        const actionsContainer = document.createElement('div');
        actionsContainer.className = hasAboveHunk ? 'hunk-expand-actions is-stacked' : 'hunk-expand-actions';

        let btnUp = null;
        let btnDown = null;

        if (hasAboveHunk) {
          infoRow.classList.add('has-stacked-expanders');

          btnDown = document.createElement('button');
          btnDown.type = 'button';
          btnDown.className = 'hunk-expand-btn expand-down';
          btnDown.title = 'Expand down (5-7 lines)';
          btnDown.setAttribute('aria-label', 'Expand down');
          btnDown.innerHTML = EXPAND_DOWN_ICON;

          btnUp = document.createElement('button');
          btnUp.type = 'button';
          btnUp.className = 'hunk-expand-btn expand-up';
          btnUp.title = 'Expand up (5-7 lines)';
          btnUp.setAttribute('aria-label', 'Expand up');
          btnUp.innerHTML = EXPAND_UP_ICON;

          actionsContainer.appendChild(btnDown);
          actionsContainer.appendChild(btnUp);
        } else {
          btnUp = document.createElement('button');
          btnUp.type = 'button';
          btnUp.className = 'hunk-expand-btn expand-single expand-up';
          btnUp.title = 'Expand up (5-7 lines)';
          btnUp.setAttribute('aria-label', 'Expand up');
          btnUp.innerHTML = EXPAND_UP_ICON;
          actionsContainer.appendChild(btnUp);
        }
        gutterCell.appendChild(actionsContainer);

        const expandUp = async () => {
          if (gapStartNew > gapEndNew) return;
          const count = Math.min(step, gapEndNew - gapStartNew + 1);
          const startNew = gapEndNew - count + 1;
          const endNew = gapEndNew;
          const startOld = Math.max(1, gapEndOld - count + 1);

          try {
            const res = await fetch(`/api/context?file=${encodeURIComponent(filePath)}&start=${startNew}&end=${endNew}`);
            if (!res.ok) return;
            const data = await res.json();
            const lines = data.context || [];
            if (!lines.length) return;

            const fragment = document.createDocumentFragment();
            lines.forEach((item, idx) => {
              const oldNum = startOld + idx;
              const newNum = item.lineNumber;
              const tr = this.createUnifiedContextRow(filePath, oldNum, newNum, item.content);
              fragment.appendChild(tr);
            });

            infoRow.parentNode.insertBefore(fragment, infoRow.nextSibling);

            gapEndNew = startNew - 1;
            gapEndOld = startOld - 1;
            newStart = startNew;
            newCount += lines.length;
            oldStart = startOld;
            oldCount += lines.length;

            if (gapStartNew > gapEndNew) {
              infoRow.remove();
            } else {
              codeLineEl.textContent = `@@ -${oldStart},${oldCount} +${newStart},${newCount} @@${suffix}`;
            }
            this.renderExistingComments();
          } catch (err) {
            console.error('Error expanding up:', err);
          }
        };

        const expandDown = async () => {
          if (gapStartNew > gapEndNew) return;
          const count = Math.min(step, gapEndNew - gapStartNew + 1);
          const startNew = gapStartNew;
          const endNew = gapStartNew + count - 1;
          const startOld = gapStartOld;

          try {
            const res = await fetch(`/api/context?file=${encodeURIComponent(filePath)}&start=${startNew}&end=${endNew}`);
            if (!res.ok) return;
            const data = await res.json();
            const lines = data.context || [];
            if (!lines.length) return;

            const fragment = document.createDocumentFragment();
            lines.forEach((item, idx) => {
              const oldNum = startOld + idx;
              const newNum = item.lineNumber;
              const tr = this.createUnifiedContextRow(filePath, oldNum, newNum, item.content);
              fragment.appendChild(tr);
            });

            infoRow.parentNode.insertBefore(fragment, infoRow);

            gapStartNew = endNew + 1;
            gapStartOld = startOld + lines.length;

            if (gapStartNew > gapEndNew) {
              infoRow.remove();
            } else {
              codeLineEl.textContent = `@@ -${oldStart},${oldCount} +${newStart},${newCount} @@${suffix}`;
            }
            this.renderExistingComments();
          } catch (err) {
            console.error('Error expanding down:', err);
          }
        };

        if (btnUp) {
          btnUp.addEventListener('click', (e) => {
            e.stopPropagation();
            expandUp();
          });
        }
        if (btnDown) {
          btnDown.addEventListener('click', (e) => {
            e.stopPropagation();
            expandDown();
          });
        }
      });

      if (totalLines > 0) {
        const rows = Array.from(tbody.querySelectorAll('tr')).filter(r => !r.classList.contains('inline-comment-row') && !r.classList.contains('inline-comment-spacer-row') && !r.classList.contains('d2h-bottom-expander-row'));
        const lastRow = rows[rows.length - 1];
        if (!lastRow) return;

        let lastNew = 0;
        let lastOld = 0;
        const num2El = lastRow.querySelector('.line-num2');
        const num1El = lastRow.querySelector('.line-num1');
        if (num2El && num2El.textContent.trim()) {
          const parsed = parseInt(num2El.textContent.trim(), 10);
          if (!isNaN(parsed)) lastNew = parsed;
        }
        if (num1El && num1El.textContent.trim()) {
          const parsed = parseInt(num1El.textContent.trim(), 10);
          if (!isNaN(parsed)) lastOld = parsed;
        }

        if (lastNew > 0 && totalLines > lastNew) {
          let bottomStartNew = lastNew + 1;
          let bottomEndNew = totalLines;
          let bottomStartOld = lastOld > 0 ? lastOld + 1 : bottomStartNew;

          const bottomRow = document.createElement('tr');
          bottomRow.className = 'd2h-bottom-expander-row';
          bottomRow.innerHTML = `
            <td class="d2h-code-linenumber d2h-info">
              <div class="hunk-expand-actions">
                <button type="button" class="hunk-expand-btn expand-single expand-down" title="Expand down (5-7 lines)" aria-label="Expand down">${EXPAND_DOWN_ICON}</button>
              </div>
            </td>
            <td class="d2h-info">
              <div class="d2h-code-line">...</div>
            </td>
          `;

          const btnBottom = bottomRow.querySelector('.hunk-expand-btn');
          btnBottom.addEventListener('click', async (e) => {
            e.stopPropagation();
            if (bottomStartNew > bottomEndNew) return;
            const count = Math.min(step, bottomEndNew - bottomStartNew + 1);
            const startNew = bottomStartNew;
            const endNew = bottomStartNew + count - 1;
            const startOld = bottomStartOld;

            try {
              const res = await fetch(`/api/context?file=${encodeURIComponent(filePath)}&start=${startNew}&end=${endNew}`);
              if (!res.ok) return;
              const data = await res.json();
              const lines = data.context || [];
              if (!lines.length) return;

              const fragment = document.createDocumentFragment();
              lines.forEach((item, idx) => {
                const oldNum = startOld + idx;
                const newNum = item.lineNumber;
                const tr = this.createUnifiedContextRow(filePath, oldNum, newNum, item.content);
                fragment.appendChild(tr);
              });

              bottomRow.parentNode.insertBefore(fragment, bottomRow);

              bottomStartNew = endNew + 1;
              bottomStartOld = startOld + lines.length;

              if (bottomStartNew > bottomEndNew) {
                bottomRow.remove();
              }
              this.renderExistingComments();
            } catch (err) {
              console.error('Error expanding bottom:', err);
            }
          });

          tbody.appendChild(bottomRow);
        }
      }
    },

    attachSplitHunkExpanders(fileEl, filePath, totalLines, step) {
      const sideDiffs = fileEl.querySelectorAll('.d2h-file-side-diff');
      if (sideDiffs.length < 2) return;
      const leftTbody = sideDiffs[0].querySelector('tbody');
      const rightTbody = sideDiffs[1].querySelector('tbody');
      if (!leftTbody || !rightTbody) return;

      const rightHunkRows = Array.from(rightTbody.querySelectorAll('tr')).filter(r => r.querySelector('td.d2h-code-side-linenumber.d2h-info'));

      rightHunkRows.forEach((rightInfoRow) => {
        const rightGutter = rightInfoRow.querySelector('td.d2h-code-side-linenumber.d2h-info');
        const rowIndex = Array.from(rightTbody.children).indexOf(rightInfoRow);
        const leftInfoRow = leftTbody.children[rowIndex];
        if (!rightGutter || !leftInfoRow) return;

        const leftCodeLine = leftInfoRow.querySelector('.d2h-code-side-line');
        const headerText = leftCodeLine ? leftCodeLine.textContent.trim() : '';
        const match = headerText.match(/^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@(.*)$/);
        if (!match) return;

        let oldStart = parseInt(match[1], 10);
        let oldCount = match[2] !== undefined ? parseInt(match[2], 10) : 1;
        let newStart = parseInt(match[3], 10);
        let newCount = match[4] !== undefined ? parseInt(match[4], 10) : 1;
        const suffix = match[5] || '';

        let prevNew = 0;
        let prevOld = 0;
        let hasAboveHunk = false;

        const prevRightRow = rightInfoRow.previousElementSibling;
        const prevLeftRow = leftInfoRow.previousElementSibling;
        if (prevRightRow) {
          const num2El = prevRightRow.querySelector('.d2h-code-side-linenumber');
          if (num2El && num2El.textContent.trim()) {
            const p2 = parseInt(num2El.textContent.trim(), 10);
            if (!isNaN(p2)) {
              prevNew = p2;
              hasAboveHunk = true;
            }
          }
        }
        if (prevLeftRow) {
          const num1El = prevLeftRow.querySelector('.d2h-code-side-linenumber');
          if (num1El && num1El.textContent.trim()) {
            const p1 = parseInt(num1El.textContent.trim(), 10);
            if (!isNaN(p1)) prevOld = p1;
          }
        }

        let gapStartNew = hasAboveHunk ? prevNew + 1 : 1;
        let gapEndNew = newStart - 1;
        let gapStartOld = hasAboveHunk ? (prevOld > 0 ? prevOld + 1 : 1) : 1;
        let gapEndOld = oldStart - 1;

        if (gapStartNew > gapEndNew) return;

        rightGutter.innerHTML = '';
        const actionsContainer = document.createElement('div');
        actionsContainer.className = hasAboveHunk ? 'hunk-expand-actions is-stacked' : 'hunk-expand-actions';

        let btnUp = null;
        let btnDown = null;

        if (hasAboveHunk) {
          leftInfoRow.classList.add('has-stacked-expanders');
          rightInfoRow.classList.add('has-stacked-expanders');

          btnDown = document.createElement('button');
          btnDown.type = 'button';
          btnDown.className = 'hunk-expand-btn expand-down';
          btnDown.title = 'Expand down (5-7 lines)';
          btnDown.setAttribute('aria-label', 'Expand down');
          btnDown.innerHTML = EXPAND_DOWN_ICON;

          btnUp = document.createElement('button');
          btnUp.type = 'button';
          btnUp.className = 'hunk-expand-btn expand-up';
          btnUp.title = 'Expand up (5-7 lines)';
          btnUp.setAttribute('aria-label', 'Expand up');
          btnUp.innerHTML = EXPAND_UP_ICON;

          actionsContainer.appendChild(btnDown);
          actionsContainer.appendChild(btnUp);
        } else {
          btnUp = document.createElement('button');
          btnUp.type = 'button';
          btnUp.className = 'hunk-expand-btn expand-single expand-up';
          btnUp.title = 'Expand up (5-7 lines)';
          btnUp.setAttribute('aria-label', 'Expand up');
          btnUp.innerHTML = EXPAND_UP_ICON;
          actionsContainer.appendChild(btnUp);
        }
        rightGutter.appendChild(actionsContainer);

        const expandUp = async () => {
          if (gapStartNew > gapEndNew) return;
          const count = Math.min(step, gapEndNew - gapStartNew + 1);
          const startNew = gapEndNew - count + 1;
          const endNew = gapEndNew;
          const startOld = Math.max(1, gapEndOld - count + 1);

          try {
            const res = await fetch(`/api/context?file=${encodeURIComponent(filePath)}&start=${startNew}&end=${endNew}`);
            if (!res.ok) return;
            const data = await res.json();
            const lines = data.context || [];
            if (!lines.length) return;

            const leftFrag = document.createDocumentFragment();
            const rightFrag = document.createDocumentFragment();

            lines.forEach((item, idx) => {
              const oldNum = startOld + idx;
              const newNum = item.lineNumber;
              const { leftTr, rightTr } = this.createSplitContextRows(filePath, oldNum, newNum, item.content);
              leftFrag.appendChild(leftTr);
              rightFrag.appendChild(rightTr);
            });

            leftInfoRow.parentNode.insertBefore(leftFrag, leftInfoRow.nextSibling);
            rightInfoRow.parentNode.insertBefore(rightFrag, rightInfoRow.nextSibling);

            gapEndNew = startNew - 1;
            gapEndOld = startOld - 1;
            newStart = startNew;
            newCount += lines.length;
            oldStart = startOld;
            oldCount += lines.length;

            if (gapStartNew > gapEndNew) {
              leftInfoRow.remove();
              rightInfoRow.remove();
            } else if (leftCodeLine) {
              leftCodeLine.textContent = `@@ -${oldStart},${oldCount} +${newStart},${newCount} @@${suffix}`;
            }
            this.renderExistingComments();
            this.scheduleSplitRowSync(fileEl);
          } catch (err) {
            console.error('Error expanding up in split view:', err);
          }
        };

        const expandDown = async () => {
          if (gapStartNew > gapEndNew) return;
          const count = Math.min(step, gapEndNew - gapStartNew + 1);
          const startNew = gapStartNew;
          const endNew = gapStartNew + count - 1;
          const startOld = gapStartOld;

          try {
            const res = await fetch(`/api/context?file=${encodeURIComponent(filePath)}&start=${startNew}&end=${endNew}`);
            if (!res.ok) return;
            const data = await res.json();
            const lines = data.context || [];
            if (!lines.length) return;

            const leftFrag = document.createDocumentFragment();
            const rightFrag = document.createDocumentFragment();

            lines.forEach((item, idx) => {
              const oldNum = startOld + idx;
              const newNum = item.lineNumber;
              const { leftTr, rightTr } = this.createSplitContextRows(filePath, oldNum, newNum, item.content);
              leftFrag.appendChild(leftTr);
              rightFrag.appendChild(rightTr);
            });

            leftInfoRow.parentNode.insertBefore(leftFrag, leftInfoRow);
            rightInfoRow.parentNode.insertBefore(rightFrag, rightInfoRow);

            gapStartNew = endNew + 1;
            gapStartOld = startOld + lines.length;

            if (gapStartNew > gapEndNew) {
              leftInfoRow.remove();
              rightInfoRow.remove();
            } else if (leftCodeLine) {
              leftCodeLine.textContent = `@@ -${oldStart},${oldCount} +${newStart},${newCount} @@${suffix}`;
            }
            this.renderExistingComments();
            this.scheduleSplitRowSync(fileEl);
          } catch (err) {
            console.error('Error expanding down in split view:', err);
          }
        };

        if (btnUp) {
          btnUp.addEventListener('click', (e) => {
            e.stopPropagation();
            expandUp();
          });
        }
        if (btnDown) {
          btnDown.addEventListener('click', (e) => {
            e.stopPropagation();
            expandDown();
          });
        }
      });

      if (totalLines > 0) {
        const rightRows = Array.from(rightTbody.querySelectorAll('tr')).filter(r => !r.classList.contains('inline-comment-row') && !r.classList.contains('inline-comment-spacer-row') && !r.classList.contains('d2h-bottom-expander-row'));
        const leftRows = Array.from(leftTbody.querySelectorAll('tr')).filter(r => !r.classList.contains('inline-comment-row') && !r.classList.contains('inline-comment-spacer-row') && !r.classList.contains('d2h-bottom-expander-row'));
        const lastRightRow = rightRows[rightRows.length - 1];
        const lastLeftRow = leftRows[leftRows.length - 1];
        if (!lastRightRow || !lastLeftRow) return;

        let lastNew = 0;
        let lastOld = 0;
        const num2El = lastRightRow.querySelector('.d2h-code-side-linenumber');
        const num1El = lastLeftRow.querySelector('.d2h-code-side-linenumber');
        if (num2El && num2El.textContent.trim()) {
          const parsed = parseInt(num2El.textContent.trim(), 10);
          if (!isNaN(parsed)) lastNew = parsed;
        }
        if (num1El && num1El.textContent.trim()) {
          const parsed = parseInt(num1El.textContent.trim(), 10);
          if (!isNaN(parsed)) lastOld = parsed;
        }

        if (lastNew > 0 && totalLines > lastNew) {
          let bottomStartNew = lastNew + 1;
          let bottomEndNew = totalLines;
          let bottomStartOld = lastOld > 0 ? lastOld + 1 : bottomStartNew;

          const leftBottomRow = document.createElement('tr');
          leftBottomRow.className = 'd2h-bottom-expander-row';
          leftBottomRow.innerHTML = `
            <td class="d2h-code-side-linenumber d2h-info"></td>
            <td class="d2h-info"><div class="d2h-code-side-line">&nbsp;</div></td>
          `;

          const rightBottomRow = document.createElement('tr');
          rightBottomRow.className = 'd2h-bottom-expander-row';
          rightBottomRow.innerHTML = `
            <td class="d2h-code-side-linenumber d2h-info">
              <div class="hunk-expand-actions">
                <button type="button" class="hunk-expand-btn expand-single expand-down" title="Expand down (5-7 lines)" aria-label="Expand down">${EXPAND_DOWN_ICON}</button>
              </div>
            </td>
            <td class="d2h-info">
              <div class="d2h-code-side-line">...</div>
            </td>
          `;

          const btnBottom = rightBottomRow.querySelector('.hunk-expand-btn');
          btnBottom.addEventListener('click', async (e) => {
            e.stopPropagation();
            if (bottomStartNew > bottomEndNew) return;
            const count = Math.min(step, bottomEndNew - bottomStartNew + 1);
            const startNew = bottomStartNew;
            const endNew = bottomStartNew + count - 1;
            const startOld = bottomStartOld;

            try {
              const res = await fetch(`/api/context?file=${encodeURIComponent(filePath)}&start=${startNew}&end=${endNew}`);
              if (!res.ok) return;
              const data = await res.json();
              const lines = data.context || [];
              if (!lines.length) return;

              const leftFrag = document.createDocumentFragment();
              const rightFrag = document.createDocumentFragment();

              lines.forEach((item, idx) => {
                const oldNum = startOld + idx;
                const newNum = item.lineNumber;
                const { leftTr, rightTr } = this.createSplitContextRows(filePath, oldNum, newNum, item.content);
                leftFrag.appendChild(leftTr);
                rightFrag.appendChild(rightTr);
              });

              leftBottomRow.parentNode.insertBefore(leftFrag, leftBottomRow);
              rightBottomRow.parentNode.insertBefore(rightFrag, rightBottomRow);

              bottomStartNew = endNew + 1;
              bottomStartOld = startOld + lines.length;

              if (bottomStartNew > bottomEndNew) {
                leftBottomRow.remove();
                rightBottomRow.remove();
              }
              this.renderExistingComments();
              this.scheduleSplitRowSync(fileEl);
            } catch (err) {
              console.error('Error expanding bottom in split view:', err);
            }
          });

          leftTbody.appendChild(leftBottomRow);
          rightTbody.appendChild(rightBottomRow);
        }
      }
    },

    highlightCode(filePath, content) {
      if (!content) return '';
      if (!this.hljs || content.length > 5000) return escapeHtml(content);
      const ext = (filePath.split('.').pop() || '').toLowerCase();
      const lang = this.hljs.getLanguage(ext) ? ext : 'plaintext';
      try {
        const res = this.hljs.highlight(content, { language: lang, ignoreIllegals: true });
        return res.value;
      } catch (e) {
        return escapeHtml(content);
      }
    },

    createUnifiedContextRow(filePath, oldNum, newNum, content) {
      const tr = document.createElement('tr');
      tr.className = 'd2h-cntx-expanded';
      const codeHtml = this.highlightCode(filePath, content);
      tr.innerHTML = `
        <td class="d2h-code-linenumber d2h-cntx" title="Click to add a review comment" style="cursor: pointer;">
          <div class="line-num1">${oldNum > 0 ? oldNum : ''}</div>
          <div class="line-num2">${newNum > 0 ? newNum : ''}</div>
        </td>
        <td class="d2h-cntx">
          <div class="d2h-code-line">
            <span class="d2h-code-line-prefix">&nbsp;</span>
            <span class="d2h-code-line-ctn hljs">${codeHtml}</span>
          </div>
        </td>
      `;
      const lineCell = tr.querySelector('.d2h-code-linenumber');
      lineCell.addEventListener('click', (ev) => {
        ev.stopPropagation();
        this.showCommentInput(filePath, newNum, tr);
      });
      return tr;
    },

    createSplitContextRows(filePath, oldNum, newNum, content) {
      const codeHtml = this.highlightCode(filePath, content);
      const leftTr = document.createElement('tr');
      leftTr.className = 'd2h-cntx-expanded';
      leftTr.innerHTML = `
        <td class="d2h-code-side-linenumber d2h-cntx" title="Click to add a review comment" style="cursor: pointer;">${oldNum > 0 ? oldNum : ''}</td>
        <td class="d2h-cntx">
          <div class="d2h-code-side-line">
            <span class="d2h-code-line-prefix">&nbsp;</span>
            <span class="d2h-code-line-ctn hljs">${codeHtml}</span>
          </div>
        </td>
      `;

      const rightTr = document.createElement('tr');
      rightTr.className = 'd2h-cntx-expanded';
      rightTr.innerHTML = `
        <td class="d2h-code-side-linenumber d2h-cntx" title="Click to add a review comment" style="cursor: pointer;">${newNum > 0 ? newNum : ''}</td>
        <td class="d2h-cntx">
          <div class="d2h-code-side-line">
            <span class="d2h-code-line-prefix">&nbsp;</span>
            <span class="d2h-code-line-ctn hljs">${codeHtml}</span>
          </div>
        </td>
      `;

      const leftCell = leftTr.querySelector('.d2h-code-side-linenumber');
      leftCell.addEventListener('click', (ev) => {
        ev.stopPropagation();
        this.showCommentInput(filePath, newNum, leftTr);
      });

      const rightCell = rightTr.querySelector('.d2h-code-side-linenumber');
      rightCell.addEventListener('click', (ev) => {
        ev.stopPropagation();
        this.showCommentInput(filePath, newNum, rightTr);
      });

      return { leftTr, rightTr };
    },

    attachLineListeners() {
      const fileWrappers = document.querySelectorAll('.d2h-file-wrapper');
      fileWrappers.forEach(fileEl => {
        const fileNameEl = fileEl.querySelector('.d2h-file-name');
        if (!fileNameEl) return;
        const filePath = fileNameEl.textContent.trim();
        if (!filePath) return;

        fileEl.setAttribute('data-file-path', filePath);
        fileEl.id = 'diff-file-' + encodeURIComponent(filePath);

        const headerEl = fileEl.querySelector('.d2h-file-header');
        if (headerEl && !fileEl.querySelector('.file-level-comments-container')) {
          const container = document.createElement('div');
          container.className = 'file-level-comments-container';
          headerEl.insertAdjacentElement('afterend', container);
        }
        const nameWrapper = headerEl ? headerEl.querySelector('.d2h-file-name-wrapper') : null;
        if (nameWrapper && !nameWrapper.querySelector('.copy-path-btn')) {
          const copyBtn = document.createElement('button');
          copyBtn.type = 'button';
          copyBtn.className = 'icon-btn copy-path-btn';
          copyBtn.title = 'Copy file path';
          copyBtn.setAttribute('aria-label', 'Copy file path');
          copyBtn.innerHTML = `<svg width="13" height="13" viewBox="0 0 16 16" fill="currentColor"><path d="M0 6.75C0 5.784.784 5 1.75 5h1.5a.75.75 0 0 1 0 1.5h-1.5a.25.25 0 0 0-.25.25v7.5c0 .138.112.25.25.25h7.5a.25.25 0 0 0 .25-.25v-1.5a.75.75 0 0 1 1.5 0v1.5A1.75 1.75 0 0 1 9.25 16h-7.5A1.75 1.75 0 0 1 0 14.25Z"/><path d="M5 1.75C5 .784 5.784 0 6.75 0h7.5C15.216 0 16 .784 16 1.75v7.5A1.75 1.75 0 0 1 14.25 11h-7.5A1.75 1.75 0 0 1 5 9.25Zm1.75-.25a.25.25 0 0 0-.25.25v7.5c0 .138.112.25.25.25h7.5a.25.25 0 0 0 .25-.25v-7.5a.25.25 0 0 0-.25-.25Z"/></svg>`;
          copyBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            this.copyFilePath(filePath);
          });
          fileNameEl.insertAdjacentElement('afterend', copyBtn);
        }
        if (headerEl) {
          let actions = headerEl.querySelector('.file-header-actions');
          if (!actions) {
            actions = document.createElement('div');
            actions.className = 'file-header-actions';
            headerEl.appendChild(actions);
          }

          const collapseLabel = headerEl.querySelector('.d2h-file-collapse');
          if (collapseLabel) {
            collapseLabel.style.display = 'inline-flex';
            if (collapseLabel.parentElement !== actions) {
              actions.appendChild(collapseLabel);
            }
            const collapseInput = collapseLabel.querySelector('.d2h-file-collapse-input');
            if (collapseInput && !collapseInput.dataset.bound) {
              collapseInput.dataset.bound = '1';
              collapseInput.addEventListener('change', (e) => {
                e.stopPropagation();
                this.handleViewedToggle(filePath, collapseInput.checked, fileEl);
              });
            }
          }

          if (!headerEl.querySelector('.file-comment-btn')) {
            const btn = document.createElement('button');
            btn.type = 'button';
            btn.className = 'btn btn-secondary file-comment-btn';
            btn.textContent = 'Comment on file';
            btn.addEventListener('click', (e) => {
              e.stopPropagation();
              this.showFileCommentInput(filePath, fileEl);
            });
            actions.appendChild(btn);
          }

          const isViewed = this.isFileViewed(filePath);
          if (this.diffMode !== 'codebase') {
            this.applyFileCollapsedState(fileEl, isViewed);
          } else {
            if (collapseLabel) collapseLabel.classList.toggle('d2h-selected', isViewed);
            const collapseInput = headerEl.querySelector('.d2h-file-collapse-input');
            if (collapseInput) collapseInput.checked = isViewed;
          }
        }

        const lineNumbers = fileEl.querySelectorAll('.d2h-code-linenumber, .d2h-code-side-linenumber');
        lineNumbers.forEach(lineEl => {
          if (lineEl.classList.contains('d2h-info') ||
              lineEl.classList.contains('d2h-emptyplaceholder') ||
              lineEl.classList.contains('d2h-code-side-emptyplaceholder')) {
            return;
          }
          lineEl.title = "Click to add a review comment or ask agent";
          lineEl.style.cursor = "pointer";
          lineEl.addEventListener('click', (e) => {
            e.stopPropagation();
            const lineNum = extractLineNumber(lineEl);
            if (!lineNum) return;

            const row = lineEl.closest('tr');
            if (row) {
              this.showCommentInput(filePath, lineNum, row);
            }
          });
        });
      });
    },

    buildCommentComposerBox(titleHtml, placeholder, onSave, onCancel, options = {}) {
      const hasAsk = options && typeof options.onAsk === 'function';
      const askTooltip = hasAsk ? `Ask ${this.agentProviderSummary}` : '';
      const hintText = hasAsk ? 'Ctrl+Enter to comment · Shift+Enter to ask' : 'Press Ctrl+Enter to save';
      const box = document.createElement('div');
      box.className = 'inline-comment-box';
      box.innerHTML = `
        <div class="comment-box-header">
          <span>${titleHtml}</span>
          <span class="comment-box-hint">${escapeHtml(hintText)}</span>
        </div>
        <textarea class="comment-textarea" placeholder="${escapeHtml(placeholder)}"></textarea>
        <div class="comment-actions">
          <button type="button" class="btn btn-secondary btn-cancel">Cancel</button>
          ${hasAsk ? `<button type="button" class="btn btn-agent-ask btn-ask-agent" title="${escapeHtml(askTooltip)}">Ask Agent</button>` : ''}
          <button type="button" class="btn btn-primary btn-save">Add Comment</button>
        </div>
      `;

      const textarea = box.querySelector('textarea');
      const saveBtn = box.querySelector('.btn-save');
      const cancelBtn = box.querySelector('.btn-cancel');
      const askBtn = box.querySelector('.btn-ask-agent');

      const save = async () => {
        const text = textarea.value.trim();
        if (!text) return;
        await onSave(text);
      };

      const ask = async () => {
        if (!hasAsk) return;
        const text = textarea.value.trim();
        if (!text) return;
        await options.onAsk(text);
      };

      saveBtn.addEventListener('click', save);
      cancelBtn.addEventListener('click', onCancel);
      if (askBtn) {
        askBtn.addEventListener('click', ask);
      }
      textarea.addEventListener('keydown', (e) => {
        if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
          e.preventDefault();
          save();
        } else if (hasAsk && e.shiftKey && !e.ctrlKey && !e.metaKey && !e.altKey && e.key === 'Enter') {
          e.preventDefault();
          ask();
        } else if (e.key === 'Escape') {
          onCancel();
        }
      });

      return { box, textarea };
    },

    showFileCommentInput(filePath, fileEl) {
      const container = fileEl.querySelector('.file-level-comments-container');
      if (!container) return;

      const existingBox = container.querySelector('.inline-file-composer');
      if (existingBox) {
        const textarea = existingBox.querySelector('textarea');
        if (textarea) textarea.focus();
        return;
      }

      const wrapper = document.createElement('div');
      wrapper.className = 'inline-file-composer';
      const { box, textarea } = this.buildCommentComposerBox(
        `<strong>Add File Note</strong> on <code>${escapeHtml(filePath)}</code>`,
        "Leave a file-level review or architecture suggestion (e.g., 'Split this module into smaller handlers')...",
        async (text) => {
          await this.addComment(filePath, 0, text);
          wrapper.remove();
          this.renderExistingComments();
        },
        () => wrapper.remove()
      );
      wrapper.appendChild(box);
      container.prepend(wrapper);
      textarea.focus();
    },

    showCommentInput(filePath, lineNumber, rowElement) {
      const nextSibling = rowElement.nextElementSibling;
      if (nextSibling && nextSibling.classList.contains('inline-comment-row')) {
        const textarea = nextSibling.querySelector('textarea');
        if (textarea) textarea.focus();
        return;
      }

      const currentPane = rowElement.closest('.d2h-file-side-diff');
      let spacerRow = null;
      let ro = null;

      if (currentPane) {
        const panes = currentPane.parentElement.querySelectorAll('.d2h-file-side-diff');
        const otherPane = panes[0] === currentPane ? panes[1] : panes[0];
        if (otherPane) {
          const currentTbody = rowElement.closest('tbody');
          const rowIndex = Array.from(currentTbody.children).indexOf(rowElement);
          const otherTbody = otherPane.querySelector('tbody');
          if (otherTbody) {
            const otherRow = otherTbody.children[rowIndex];
            if (otherRow) {
              spacerRow = document.createElement('tr');
              spacerRow.className = 'inline-comment-spacer-row composer-spacer-row';
              spacerRow.innerHTML = `<td colspan="${otherRow.children.length || 2}" class="inline-comment-spacer"></td>`;
              otherRow.parentNode.insertBefore(spacerRow, otherRow.nextSibling);
            }
          }
        }
      }

      const commentRow = document.createElement('tr');
      commentRow.className = 'inline-comment-row';
      const colSpan = rowElement.children.length || 2;
      const td = document.createElement('td');
      td.setAttribute('colspan', String(colSpan));
      commentRow.appendChild(td);

      const cleanup = () => {
        if (ro) ro.disconnect();
        if (spacerRow) spacerRow.remove();
        commentRow.remove();
      };

      const { box, textarea } = this.buildCommentComposerBox(
        `<strong>Add Comment</strong> on <code>${escapeHtml(filePath)}:${lineNumber}</code>`,
        "Leave a review comment or ask the connected agent a question about this line...",
        async (text) => {
          await this.addComment(filePath, lineNumber, text);
          cleanup();
          this.renderExistingComments();
        },
        cleanup,
        {
          onAsk: async (question) => {
            cleanup();
            await this.askAgentInline(filePath, lineNumber, question);
          }
        }
      );
      td.appendChild(box);

      rowElement.parentNode.insertBefore(commentRow, rowElement.nextSibling);

      if (spacerRow) {
        ro = new ResizeObserver(() => {
          if (spacerRow && spacerRow.isConnected && commentRow.isConnected) {
            spacerRow.style.height = `${commentRow.offsetHeight}px`;
          }
        });
        ro.observe(commentRow);
      }

      textarea.focus();
    },

    async addComment(filePath, line, text) {
      try {
        const res = await fetch('/api/comments', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ filePath, line, text })
        });
        if (!res.ok) {
          this.showToast('Failed to save comment');
          return;
        }
        const savedComment = await res.json();
        this.comments.push(savedComment);
        if (!filePath) {
          this.showToast('General architecture note added');
        } else if (!line) {
          this.showToast(`Comment added to ${filePath}`);
        } else {
          this.showToast(`Comment added to ${filePath}:${line}`);
        }
      } catch (err) {
        console.error('Error saving comment:', err);
      }
    },

    async deleteComment(id) {
      try {
        await fetch(`/api/comments?id=${encodeURIComponent(id)}`, { method: 'DELETE' });
        this.comments = this.comments.filter(c => c.id !== id);
        if (this.editingCommentId === id) {
          this.cancelEditComment();
        }
        if (this.comments.length === 0) {
          this.confirmClearAll = false;
        }
        this.renderExistingComments();
        if (this.commentsPromptPreview) {
          await this.refreshPromptPreview();
        }
        this.showToast('Comment deleted');
      } catch (err) {
        console.error('Error deleting comment:', err);
      }
    },

    async updateComment(comment, newText) {
      const trimmed = (newText || '').trim();
      if (!trimmed) return false;
      try {
        const res = await fetch('/api/comments', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            id: comment.id,
            filePath: comment.filePath,
            line: comment.line,
            text: trimmed
          })
        });
        if (!res.ok) {
          this.showToast('Failed to update comment');
          return false;
        }
        const updated = await res.json();
        this.comments = this.comments.map(c => c.id === updated.id ? updated : c);
        this.renderExistingComments();
        if (this.commentsPromptPreview) {
          await this.refreshPromptPreview();
        }
        this.showToast('Comment updated');
        return true;
      } catch (err) {
        console.error('Error updating comment:', err);
        this.showToast('Failed to update comment');
        return false;
      }
    },

    openCommentsModal() {
      this.commentsModalOpen = true;
      this.confirmClearAll = false;
      this.commentsPromptPreview = false;
      this.editingCommentId = null;
    },

    closeCommentsModal() {
      this.commentsModalOpen = false;
      this.confirmClearAll = false;
      this.editingCommentId = null;
    },

    applyViewedFilesFromList(list) {
      const next = {};
      for (const f of (list || [])) {
        if (f) next[f] = true;
      }
      this.viewedFiles = next;
    },

    syncViewedFilesToDOM() {
      const wrappers = document.querySelectorAll('#diff-viewer .d2h-file-wrapper');
      wrappers.forEach(fileEl => {
        const filePath = fileEl.getAttribute('data-file-path');
        if (!filePath) return;
        const isViewed = this.isFileViewed(filePath);
        if (this.diffMode !== 'codebase') {
          this.applyFileCollapsedState(fileEl, isViewed);
        } else {
          const label = fileEl.querySelector('.d2h-file-collapse');
          const input = fileEl.querySelector('.d2h-file-collapse-input');
          if (label) label.classList.toggle('d2h-selected', isViewed);
          if (input) input.checked = isViewed;
        }
      });
    },

    async loadSessions(restoreViewed = false) {
      try {
        const res = await fetch('/api/sessions');
        if (!res.ok) return;
        const data = await res.json();
        this.sessions = data.sessions || [];
        this.activeSessionId = data.activeSessionId || '';
        if (restoreViewed && this.activeSessionId) {
          const active = this.sessions.find(s => s.id === this.activeSessionId);
          if (active) {
            this.applyViewedFilesFromList(active.viewedFiles);
          }
        }
      } catch (err) {
        console.error('Error loading sessions:', err);
      }
    },

    async syncViewedFiles() {
      if (!this.activeSessionId) return;
      const viewedList = Object.keys(this.viewedFiles || {}).filter(k => this.viewedFiles[k]);
      try {
        await fetch('/api/sessions', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            id: this.activeSessionId,
            viewedFiles: viewedList,
            mode: this.diffMode,
            ref: this.ref
          })
        });
      } catch (err) {
        console.error('Error syncing viewed files:', err);
      }
    },

    async openSessionsModal() {
      this.sessionsModalOpen = true;
      this.renamingSessionId = null;
      this.renamingSessionDraft = '';
      this.$nextTick(() => {
        const input = document.querySelector('.sessions-modal .session-name-input');
        if (input) input.focus();
      });
      await this.loadSessions(false);
    },

    closeSessionsModal() {
      this.sessionsModalOpen = false;
      this.renamingSessionId = null;
      this.renamingSessionDraft = '';
      this.inspectedSessionId = null;
    },

    async openFeedbackModal() {
      this.feedbackModalOpen = true;
      this.feedbackError = '';
      this.$nextTick(() => {
        const input = document.querySelector('.feedback-modal .feedback-title-input');
        if (input) input.focus();
      });
      await this.loadFeedback();
    },

    closeFeedbackModal() {
      this.feedbackModalOpen = false;
      this.feedbackError = '';
    },

    async loadFeedback() {
      this.feedbackLoading = true;
      try {
        const res = await fetch('/api/feedback');
        const data = await res.json();
        if (!res.ok) {
          this.feedbackError = data.error || 'Failed to load feedback reports';
          return;
        }
        this.feedbackFilePath = data.filePath || '';
        this.feedbackEntries = Array.isArray(data.entries) ? data.entries : [];
      } catch (err) {
        console.error('Error loading feedback:', err);
        this.feedbackError = 'Failed to load feedback reports';
      } finally {
        this.feedbackLoading = false;
      }
    },

    async submitFeedback() {
      const title = (this.feedbackTitle || '').trim();
      const description = (this.feedbackDescription || '').trim();
      if (!title && !description) {
        this.feedbackError = 'Please enter a title or description.';
        return;
      }
      this.feedbackSubmitting = true;
      this.feedbackError = '';
      const contextParts = [`mode=${this.diffMode}`];
      if (this.diffMode !== 'codebase') {
        contextParts.push(`view=${this.viewMode}`);
        if (this.ref) contextParts.push(`ref=${this.ref}`);
      }
      try {
        const res = await fetch('/api/feedback', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            kind: this.feedbackKind || 'bug',
            title,
            description,
            context: contextParts.join(' ')
          })
        });
        const data = await res.json();
        if (!res.ok) {
          this.feedbackError = data.error || 'Failed to save feedback';
          return;
        }
        this.feedbackFilePath = data.filePath || this.feedbackFilePath;
        this.feedbackEntries = Array.isArray(data.entries) ? data.entries : this.feedbackEntries;
        this.feedbackTitle = '';
        this.feedbackDescription = '';
        this.showToast('Saved feedback outside git repository');
        this.$nextTick(() => {
          const input = document.querySelector('.feedback-modal .feedback-title-input');
          if (input) input.focus();
        });
      } catch (err) {
        console.error('Error saving feedback:', err);
        this.feedbackError = 'Failed to save feedback';
      } finally {
        this.feedbackSubmitting = false;
      }
    },

    async createSession() {
      const name = (this.newSessionName || '').trim();
      try {
        const res = await fetch('/api/sessions', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            name,
            mode: this.diffMode,
            ref: this.ref,
            activate: true
          })
        });
        if (!res.ok) {
          this.showToast('Failed to create session');
          return;
        }
        const data = await res.json();
        this.activeSessionId = data.activeSessionId || (data.session && data.session.id) || '';
        this.comments = [];
        this.viewedFiles = {};
        this.newSessionName = '';
        this.renderExistingComments();
        this.syncViewedFilesToDOM();
        await this.loadSessions(false);
        this.showToast(`Created session: ${(data.session && data.session.name) || 'New Session'}`);
      } catch (err) {
        console.error('Error creating session:', err);
        this.showToast('Failed to create session');
      }
    },

    async activateSession(id) {
      if (!id || id === this.activeSessionId) return;
      try {
        const res = await fetch('/api/sessions/activate', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ id })
        });
        if (!res.ok) {
          this.showToast('Failed to switch session');
          return;
        }
        const data = await res.json();
        const sess = data.session || {};
        this.activeSessionId = data.activeSessionId || sess.id || id;
        this.comments = sess.comments || [];
        this.applyViewedFilesFromList(sess.viewedFiles);
        this.renderExistingComments();
        this.syncViewedFilesToDOM();
        await this.loadSessions(false);
        this.showToast(`Switched to session: ${sess.name || 'Session'}`);
      } catch (err) {
        console.error('Error activating session:', err);
        this.showToast('Failed to switch session');
      }
    },

    startRenameSession(session) {
      this.renamingSessionId = session.id;
      this.renamingSessionDraft = session.name || '';
      this.$nextTick(() => {
        const inp = document.querySelector('.session-rename-input');
        if (inp) {
          inp.focus();
          inp.select();
        }
      });
    },

    cancelRenameSession() {
      this.renamingSessionId = null;
      this.renamingSessionDraft = '';
    },

    async submitRenameSession(id) {
      const name = (this.renamingSessionDraft || '').trim();
      if (!name) return;
      try {
        const res = await fetch('/api/sessions', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ id, name })
        });
        if (res.ok) {
          this.renamingSessionId = null;
          this.renamingSessionDraft = '';
          await this.loadSessions(false);
          this.showToast('Session renamed');
        }
      } catch (err) {
        console.error('Error renaming session:', err);
        this.showToast('Failed to rename session');
      }
    },

    async deleteSession(id) {
      if (!id) return;
      const wasActive = id === this.activeSessionId;
      try {
        const res = await fetch(`/api/sessions?id=${encodeURIComponent(id)}`, {
          method: 'DELETE'
        });
        if (!res.ok) {
          this.showToast('Failed to delete session');
          return;
        }
        const data = await res.json();
        if (this.inspectedSessionId === id) {
          this.inspectedSessionId = null;
        }
        if (wasActive && data.session) {
          this.activeSessionId = data.activeSessionId || data.session.id || '';
          this.comments = data.session.comments || [];
          this.applyViewedFilesFromList(data.session.viewedFiles);
          this.renderExistingComments();
          this.syncViewedFilesToDOM();
        }
        await this.loadSessions(false);
        this.showToast('Session deleted');
      } catch (err) {
        console.error('Error deleting session:', err);
        this.showToast('Failed to delete session');
      }
    },

    toggleInspectSession(id) {
      this.inspectedSessionId = this.inspectedSessionId === id ? null : id;
    },

    formatSessionTime(iso) {
      if (!iso) return '';
      const d = new Date(iso);
      if (Number.isNaN(d.getTime())) return '';
      const diffSec = Math.floor((Date.now() - d.getTime()) / 1000);
      if (diffSec < 60) return 'just now';
      if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m ago`;
      if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ago`;
      return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
    },

    async refreshPromptPreview() {
      try {
        const res = await fetch('/api/export', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ saveToFile: false })
        });
        if (res.ok) {
          const data = await res.json();
          this.promptPreviewText = data.prompt || '';
        }
      } catch (err) {
        console.error('Error previewing prompt:', err);
      }
    },

    async togglePromptPreview() {
      this.commentsPromptPreview = !this.commentsPromptPreview;
      if (this.commentsPromptPreview) {
        await this.refreshPromptPreview();
      }
    },

    startEditComment(comment) {
      this.editingCommentId = comment.id;
      this.editingCommentDraft = comment.text;
      this.$nextTick(() => {
        const ta = document.querySelector('.modal-edit-textarea, .general-edit-textarea');
        if (ta) ta.focus();
      });
    },

    cancelEditComment() {
      this.editingCommentId = null;
      this.editingCommentDraft = '';
    },

    async submitEditComment(comment) {
      const ok = await this.updateComment(comment, this.editingCommentDraft);
      if (ok) {
        this.cancelEditComment();
      }
    },

    async clearAllComments() {
      try {
        const res = await fetch('/api/clear', { method: 'POST' });
        if (!res.ok) {
          this.showToast('Failed to clear comments');
          return;
        }
        this.comments = [];
        this.confirmClearAll = false;
        this.editingCommentId = null;
        this.promptPreviewText = 'No review comments provided.';
        this.renderExistingComments();
        this.showToast('Cleared all comments');
      } catch (err) {
        console.error('Error clearing comments:', err);
        this.showToast('Failed to clear comments');
      }
    },

    async jumpToComment(comment) {
      this.closeCommentsModal();
      if (!comment.filePath) {
        const generalEl = document.querySelector('.general-notes-section');
        if (generalEl) {
          this.scrollElementBelowHeader(generalEl, 'smooth');
          this.flashHighlight(generalEl);
        }
        return;
      }

      if (this.diffMode === 'codebase') {
        await this.openCodebaseFile(comment.filePath, comment.line);
        if (comment.line <= 0) {
          const fileNotes = document.querySelector('.file-level-comments-container') || document.querySelector('.d2h-file-header');
          this.flashHighlight(fileNotes);
        }
        return;
      }

      const fileEl = document.querySelector(`[data-file-path="${CSS.escape(comment.filePath)}"]`);
      if (!fileEl) {
        this.showToast(`File ${comment.filePath} is not in the current diff view`);
        return;
      }

      if (fileEl.classList.contains('filter-hidden')) {
        this.clearFileFilter();
      }

      if (fileEl.classList.contains('is-viewed') || fileEl.querySelector('.d2h-d-none')) {
        this.applyFileCollapsedState(fileEl, false);
        this.viewedFiles = { ...this.viewedFiles, [comment.filePath]: false };
        this.syncViewedFiles();
        this.scheduleSplitRowSync(fileEl);
      }

      this.activeFile = comment.filePath;
      this.scrollSpyPausedUntil = Date.now() + 500;

      if (comment.line <= 0) {
        this.scrollElementBelowHeader(fileEl, 'smooth');
        const notesEl = fileEl.querySelector('.file-level-comments-container') || fileEl.querySelector('.d2h-file-header');
        this.flashHighlight(notesEl);
        return;
      }

      let targetRow = null;
      const sideDiffs = fileEl.querySelectorAll('.d2h-file-side-diff');
      if (sideDiffs.length >= 2) {
        for (const pane of [sideDiffs[1], sideDiffs[0]]) {
          for (const el of pane.querySelectorAll('.d2h-code-side-linenumber')) {
            if (extractLineNumber(el) === comment.line) {
              targetRow = el.closest('tr');
              break;
            }
          }
          if (targetRow) break;
        }
      } else {
        for (const el of fileEl.querySelectorAll('.d2h-code-linenumber')) {
          if (extractLineNumber(el) === comment.line) {
            targetRow = el.closest('tr');
            break;
          }
        }
      }

      if (targetRow) {
        targetRow.scrollIntoView({ behavior: 'smooth', block: 'center' });
        this.flashHighlight(targetRow);
      } else {
        this.scrollElementBelowHeader(fileEl, 'smooth');
        this.showToast(`Line ${comment.line} in ${comment.filePath} is outside current diff hunks`);
      }
    },

    createCommentCardElement(comment, headerLabel, extraClass) {
      const card = document.createElement('div');
      card.className = `existing-comment-card${extraClass ? ' ' + extraClass : ''}`;
      card.innerHTML = `
        <div class="existing-comment-header">
          <span><strong>${escapeHtml(headerLabel)}</strong></span>
          <div class="existing-comment-actions">
            <button type="button" class="btn btn-secondary btn-xs btn-edit-comment">Edit</button>
            <button type="button" class="btn btn-danger btn-xs btn-delete-comment" data-id="${escapeHtml(comment.id)}">Delete</button>
          </div>
        </div>
        <div class="existing-comment-body">${escapeHtml(comment.text)}</div>
      `;

      const editBtn = card.querySelector('.btn-edit-comment');
      const bodyEl = card.querySelector('.existing-comment-body');
      editBtn.addEventListener('click', (e) => {
        e.stopPropagation();
        if (card.querySelector('.inline-edit-box')) return;

        editBtn.style.display = 'none';
        bodyEl.style.display = 'none';

        const editBox = document.createElement('div');
        editBox.className = 'inline-edit-box';
        editBox.innerHTML = `
          <textarea class="comment-textarea"></textarea>
          <div class="comment-actions">
            <button type="button" class="btn btn-secondary btn-sm btn-cancel-edit">Cancel</button>
            <button type="button" class="btn btn-primary btn-sm btn-save-edit">Save</button>
          </div>
        `;
        const textarea = editBox.querySelector('textarea');
        textarea.value = comment.text;
        const closeEdit = () => {
          editBox.remove();
          bodyEl.style.display = '';
          editBtn.style.display = '';
        };
        const saveEdit = async () => {
          const val = textarea.value.trim();
          if (!val) return;
          await this.updateComment(comment, val);
        };
        editBox.querySelector('.btn-cancel-edit').addEventListener('click', closeEdit);
        editBox.querySelector('.btn-save-edit').addEventListener('click', saveEdit);
        textarea.addEventListener('keydown', (ev) => {
          if ((ev.ctrlKey || ev.metaKey) && ev.key === 'Enter') {
            ev.preventDefault();
            saveEdit();
          } else if (ev.key === 'Escape') {
            ev.stopPropagation();
            closeEdit();
          }
        });
        card.appendChild(editBox);
        textarea.focus();
      });

      return card;
    },

    renderExistingComments() {
      document.querySelectorAll('.rendered-comment-row, .rendered-comment-spacer-row, .rendered-file-comment-card').forEach(el => el.remove());

      const fileWrappers = document.querySelectorAll('.d2h-file-wrapper');
      fileWrappers.forEach(fileEl => {
        const fileNameEl = fileEl.querySelector('.d2h-file-name');
        if (!fileNameEl) return;
        const filePath = fileNameEl.textContent.trim();

        const fileLevelContainer = fileEl.querySelector('.file-level-comments-container');
        const fileComments = this.comments.filter(c => c.filePath === filePath);
        fileComments.forEach(comment => {
          if (comment.line <= 0) {
            if (fileLevelContainer) {
              const card = this.createCommentCardElement(comment, 'File Note', 'rendered-file-comment-card');
              const delBtn = card.querySelector('.btn-delete-comment');
              if (delBtn) {
                delBtn.addEventListener('click', async () => {
                  await this.deleteComment(comment.id);
                });
              }
              fileLevelContainer.appendChild(card);
            }
            return;
          }

          let targetRow = null;

          const sideDiffs = fileEl.querySelectorAll('.d2h-file-side-diff');
          if (sideDiffs.length >= 2) {
            const rightPane = sideDiffs[1];
            const leftPane = sideDiffs[0];

            for (const pane of [rightPane, leftPane]) {
              const lines = pane.querySelectorAll('.d2h-code-side-linenumber');
              for (const el of lines) {
                if (extractLineNumber(el) === comment.line) {
                  targetRow = el.closest('tr');
                  break;
                }
              }
              if (targetRow) break;
            }
          } else {
            const lines = fileEl.querySelectorAll('.d2h-code-linenumber');
            for (const el of lines) {
              if (extractLineNumber(el) === comment.line) {
                targetRow = el.closest('tr');
                break;
              }
            }
          }

          if (targetRow) {
            this.insertCommentCard(targetRow, comment);
          }
        });
      });
      this.renderInlineQuestions();
      this.scheduleSplitRowSync();
    },

    insertCommentCard(rowElement, comment) {
      const currentPane = rowElement.closest('.d2h-file-side-diff');
      let spacerRow = null;
      let ro = null;

      if (currentPane) {
        const panes = currentPane.parentElement.querySelectorAll('.d2h-file-side-diff');
        const otherPane = panes[0] === currentPane ? panes[1] : panes[0];
        if (otherPane) {
          const currentTbody = rowElement.closest('tbody');
          const rowIndex = Array.from(currentTbody.children).indexOf(rowElement);
          const otherTbody = otherPane.querySelector('tbody');
          if (otherTbody) {
            const otherRow = otherTbody.children[rowIndex];
            if (otherRow) {
              spacerRow = document.createElement('tr');
              spacerRow.className = 'inline-comment-spacer-row rendered-comment-spacer-row';
              spacerRow.innerHTML = `<td colspan="${otherRow.children.length || 2}" class="inline-comment-spacer"></td>`;
              otherRow.parentNode.insertBefore(spacerRow, otherRow.nextSibling);
            }
          }
        }
      }

      const commentRow = document.createElement('tr');
      commentRow.className = 'rendered-comment-row';
      const colSpan = rowElement.children.length || 2;
      const td = document.createElement('td');
      td.setAttribute('colspan', String(colSpan));
      const card = this.createCommentCardElement(comment, `Line ${comment.line}`, '');
      td.appendChild(card);
      commentRow.appendChild(td);

      rowElement.parentNode.insertBefore(commentRow, rowElement.nextSibling);

      if (spacerRow) {
        ro = new ResizeObserver(() => {
          if (spacerRow && spacerRow.isConnected && commentRow.isConnected) {
            spacerRow.style.height = `${commentRow.offsetHeight}px`;
          }
        });
        ro.observe(commentRow);
      }

      const delBtn = commentRow.querySelector('.btn-delete-comment');
      if (delBtn) {
        delBtn.addEventListener('click', async () => {
          if (ro) ro.disconnect();
          if (spacerRow) spacerRow.remove();
          commentRow.remove();
          await this.deleteComment(comment.id);
        });
      }
    },

    async askAgentInline(filePath, lineNumber, question, existingThreadId = null) {
      const trimmed = (question || '').trim();
      if (!trimmed) return;

      let thread = existingThreadId
        ? this.inlineQuestions.find(t => t.id === existingThreadId)
        : null;

      const providerLabel = this.agentProviderSummary;
      const exchange = {
        id: 'qa-ex-' + Date.now() + '-' + Math.random().toString(36).slice(2, 6),
        question: trimmed,
        answer: '',
        error: '',
        loading: true,
        provider: providerLabel,
        timestamp: new Date().toISOString()
      };

      if (thread) {
        thread.followUpOpen = false;
        thread.followUpDraft = '';
        thread.exchanges.push(exchange);
      } else {
        thread = {
          id: 'qa-thread-' + Date.now() + '-' + Math.random().toString(36).slice(2, 6),
          filePath,
          line: lineNumber,
          followUpOpen: false,
          followUpDraft: '',
          exchanges: [exchange]
        };
        this.inlineQuestions.push(thread);
      }

      this.renderInlineQuestions();

      try {
        const payload = {
          question: trimmed,
          filePath,
          line: lineNumber
        };
        if (this.agentConfig.provider === 'local' && this.agentConfig.sessionHarness && this.agentConfig.sessionId) {
          payload.sessionHarness = this.agentConfig.sessionHarness;
          payload.sessionId = this.agentConfig.sessionId;
        }
        const res = await fetch('/api/agent/ask', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });
        const data = await res.json();
        if (!res.ok) {
          exchange.loading = false;
          exchange.error = data.error || 'Agent request failed';
          this.renderInlineQuestions();
          return;
        }
        exchange.loading = false;
        exchange.answer = data.answer || '';
        if (data.provider) exchange.provider = data.provider;
        if (data.timestamp) exchange.timestamp = data.timestamp;
        if (Array.isArray(data.messages)) {
          this.agentMessages = data.messages;
        }
        this.renderInlineQuestions();
      } catch (err) {
        exchange.loading = false;
        exchange.error = 'Failed to communicate with agent';
        console.error('Error asking agent inline:', err);
        this.renderInlineQuestions();
      }
    },

    dismissInlineQuestion(threadId) {
      this.inlineQuestions = this.inlineQuestions.filter(t => t.id !== threadId);
      this.renderInlineQuestions();
    },

    renderInlineQuestions() {
      document.querySelectorAll('.inline-agent-qa-row, .inline-agent-qa-spacer-row').forEach(el => el.remove());
      if (!this.inlineQuestions || this.inlineQuestions.length === 0) {
        this.scheduleSplitRowSync();
        return;
      }

      const fileWrappers = document.querySelectorAll('.d2h-file-wrapper');
      fileWrappers.forEach(fileEl => {
        const fileNameEl = fileEl.querySelector('.d2h-file-name');
        if (!fileNameEl) return;
        const filePath = fileNameEl.textContent.trim();

        const fileThreads = this.inlineQuestions.filter(t => t.filePath === filePath && t.line > 0);
        fileThreads.forEach(thread => {
          let targetRow = null;
          const sideDiffs = fileEl.querySelectorAll('.d2h-file-side-diff');
          if (sideDiffs.length >= 2) {
            const rightPane = sideDiffs[1];
            const leftPane = sideDiffs[0];
            for (const pane of [rightPane, leftPane]) {
              const lines = pane.querySelectorAll('.d2h-code-side-linenumber');
              for (const el of lines) {
                if (extractLineNumber(el) === thread.line) {
                  targetRow = el.closest('tr');
                  break;
                }
              }
              if (targetRow) break;
            }
          } else {
            const lines = fileEl.querySelectorAll('.d2h-code-linenumber');
            for (const el of lines) {
              if (extractLineNumber(el) === thread.line) {
                targetRow = el.closest('tr');
                break;
              }
            }
          }

          if (targetRow) {
            this.insertInlineQuestionCard(targetRow, thread);
          }
        });
      });
      this.scheduleSplitRowSync();
    },

    insertInlineQuestionCard(rowElement, thread) {
      let anchorRow = rowElement;
      while (anchorRow.nextElementSibling &&
        (anchorRow.nextElementSibling.classList.contains('rendered-comment-row') ||
         anchorRow.nextElementSibling.classList.contains('inline-agent-qa-row'))) {
        anchorRow = anchorRow.nextElementSibling;
      }

      const currentPane = rowElement.closest('.d2h-file-side-diff');
      let spacerRow = null;
      let ro = null;

      if (currentPane) {
        const panes = currentPane.parentElement.querySelectorAll('.d2h-file-side-diff');
        const otherPane = panes[0] === currentPane ? panes[1] : panes[0];
        if (otherPane) {
          const currentTbody = rowElement.closest('tbody');
          const anchorIndex = Array.from(currentTbody.children).indexOf(anchorRow);
          const otherTbody = otherPane.querySelector('tbody');
          if (otherTbody) {
            const otherAnchor = otherTbody.children[anchorIndex];
            if (otherAnchor) {
              spacerRow = document.createElement('tr');
              spacerRow.className = 'inline-comment-spacer-row inline-agent-qa-spacer-row';
              spacerRow.innerHTML = `<td colspan="${otherAnchor.children.length || 2}" class="inline-comment-spacer"></td>`;
              otherAnchor.parentNode.insertBefore(spacerRow, otherAnchor.nextSibling);
            }
          }
        }
      }

      const qaRow = document.createElement('tr');
      qaRow.className = 'inline-agent-qa-row';
      qaRow.setAttribute('data-qa-thread-id', thread.id);
      const colSpan = rowElement.children.length || 2;
      const td = document.createElement('td');
      td.setAttribute('colspan', String(colSpan));

      const exchanges = thread.exchanges || [];
      const latestExchange = exchanges[exchanges.length - 1] || {};
      const providerLabel = latestExchange.provider || this.agentProviderSummary;
      const latestAnswer = [...exchanges].reverse().find(e => e.answer && !e.loading)?.answer || '';
      const isLoading = exchanges.some(e => e.loading);

      const exchangesHtml = exchanges.map(ex => {
        let replyHtml = '';
        if (ex.loading) {
          replyHtml = `
            <div class="inline-agent-qa-loading">
              <span class="inline-agent-qa-spinner" aria-hidden="true"></span>
              <span>Asking ${escapeHtml(ex.provider || this.agentProviderSummary)}...</span>
            </div>
          `;
        } else if (ex.error) {
          replyHtml = `
            <div class="inline-agent-qa-error">
              <span class="inline-agent-qa-error-text">${escapeHtml(ex.error)}</span>
              <button type="button" class="btn btn-secondary btn-xs btn-configure-agent">Configure Agent</button>
            </div>
          `;
        } else {
          replyHtml = `
            <div class="inline-agent-qa-answer">
              <span class="inline-agent-qa-role inline-agent-qa-role-agent">Agent</span>
              <div class="inline-agent-qa-answer-body">${this.formatAgentMessage(ex.answer)}</div>
            </div>
          `;
        }
        return `
          <div class="inline-agent-qa-exchange">
            <div class="inline-agent-qa-question">
              <span class="inline-agent-qa-role">You</span>
              <div class="inline-agent-qa-question-text">${escapeHtml(ex.question)}</div>
            </div>
            ${replyHtml}
          </div>
        `;
      }).join('');

      const card = document.createElement('div');
      card.className = 'inline-agent-qa-card';
      card.setAttribute('data-qa-thread-id', thread.id);
      card.innerHTML = `
        <div class="inline-agent-qa-header">
          <div class="inline-agent-qa-title">
            <span class="inline-agent-qa-pill">Agent Q&amp;A</span>
            <span class="inline-agent-qa-loc">Line ${thread.line}</span>
            <span class="inline-agent-qa-provider" title="${escapeHtml(providerLabel)}">${escapeHtml(providerLabel)}</span>
          </div>
          <div class="inline-agent-qa-actions">
            <button type="button" class="btn btn-secondary btn-xs btn-qa-followup" ${isLoading ? 'disabled' : ''}>Follow up</button>
            <button type="button" class="btn btn-secondary btn-xs btn-qa-copy" ${latestAnswer ? '' : 'disabled'} title="Copy latest answer">Copy</button>
            <button type="button" class="icon-btn btn-qa-dismiss" title="Dismiss Q&A" aria-label="Dismiss Q&A">&times;</button>
          </div>
        </div>
        <div class="inline-agent-qa-thread">${exchangesHtml}</div>
        ${thread.followUpOpen ? `
          <div class="inline-agent-qa-followup">
            <input type="text" class="select-input inline-agent-qa-followup-input" placeholder="Ask a follow-up question about this line..." value="${escapeHtml(thread.followUpDraft || '')}" />
            <div class="inline-agent-qa-followup-btns">
              <button type="button" class="btn btn-secondary btn-xs btn-qa-followup-cancel">Cancel</button>
              <button type="button" class="btn btn-agent-ask btn-xs btn-qa-followup-send">Ask</button>
            </div>
          </div>
        ` : ''}
      `;

      const followUpBtn = card.querySelector('.btn-qa-followup');
      if (followUpBtn) {
        followUpBtn.addEventListener('click', (e) => {
          e.stopPropagation();
          thread.followUpOpen = true;
          this.renderInlineQuestions();
          const inp = document.querySelector(`.inline-agent-qa-card[data-qa-thread-id="${CSS.escape(thread.id)}"] .inline-agent-qa-followup-input`);
          if (inp) inp.focus();
        });
      }

      const copyBtn = card.querySelector('.btn-qa-copy');
      if (copyBtn) {
        copyBtn.addEventListener('click', async (e) => {
          e.stopPropagation();
          if (!latestAnswer) return;
          await this.copyTextToClipboard(latestAnswer);
          this.showToast('Copied agent answer');
        });
      }

      const dismissBtn = card.querySelector('.btn-qa-dismiss');
      if (dismissBtn) {
        dismissBtn.addEventListener('click', (e) => {
          e.stopPropagation();
          if (ro) ro.disconnect();
          this.dismissInlineQuestion(thread.id);
        });
      }

      card.querySelectorAll('.btn-configure-agent').forEach(btn => {
        btn.addEventListener('click', (e) => {
          e.stopPropagation();
          if (this.agentConfig.provider !== 'local') {
            this.agentSettingsOpen = true;
          }
          this.openAgentModal();
        });
      });

      const followUpInput = card.querySelector('.inline-agent-qa-followup-input');
      if (followUpInput) {
        followUpInput.addEventListener('input', (e) => {
          thread.followUpDraft = e.target.value;
        });
        const submitFollowUp = async () => {
          const val = followUpInput.value.trim();
          if (!val) return;
          await this.askAgentInline(thread.filePath, thread.line, val, thread.id);
        };
        const cancelFollowUp = () => {
          thread.followUpOpen = false;
          thread.followUpDraft = '';
          this.renderInlineQuestions();
        };
        followUpInput.addEventListener('keydown', (e) => {
          if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            submitFollowUp();
          } else if (e.key === 'Escape') {
            e.stopPropagation();
            cancelFollowUp();
          }
        });
        const sendBtn = card.querySelector('.btn-qa-followup-send');
        const cancelBtn = card.querySelector('.btn-qa-followup-cancel');
        if (sendBtn) sendBtn.addEventListener('click', (e) => { e.stopPropagation(); submitFollowUp(); });
        if (cancelBtn) cancelBtn.addEventListener('click', (e) => { e.stopPropagation(); cancelFollowUp(); });
      }

      td.appendChild(card);
      qaRow.appendChild(td);
      anchorRow.parentNode.insertBefore(qaRow, anchorRow.nextSibling);

      if (spacerRow) {
        ro = new ResizeObserver(() => {
          if (spacerRow && spacerRow.isConnected && qaRow.isConnected) {
            spacerRow.style.height = `${qaRow.offsetHeight}px`;
          }
        });
        ro.observe(qaRow);
      }
    },

    async copyTextToClipboard(text) {
      let copied = false;
      if (navigator.clipboard && navigator.clipboard.writeText) {
        try {
          await navigator.clipboard.writeText(text);
          copied = true;
        } catch (_) {}
      }
      if (!copied) {
        const ta = document.createElement('textarea');
        ta.value = text;
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.focus();
        ta.select();
        try {
          document.execCommand('copy');
          copied = true;
        } catch (_) {}
        ta.remove();
      }
      return copied;
    },

    async copyFilePath(filePath) {
      if (!filePath) return;
      await this.copyTextToClipboard(filePath);
      this.showToast(`Copied path: ${filePath}`);
    },

    async copyPrompt() {
      try {
        const res = await fetch('/api/export', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ saveToFile: false })
        });
        const data = await res.json();
        const text = data.prompt || '';
        await this.copyTextToClipboard(text);
        this.showToast('Copied formatted prompt to clipboard!');
      } catch (err) {
        console.error('Error copying prompt:', err);
        this.showToast('Failed to copy prompt');
      }
    },

    async saveToFile() {
      try {
        const res = await fetch('/api/export', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ saveToFile: true, filename: '.review.md' })
        });
        await res.json();
        this.showToast('Saved review to .review.md in repository root!');
      } catch (err) {
        console.error('Error saving review file:', err);
      }
    },

    async openAgentModal() {
      this.agentModalOpen = true;
      this.agentError = '';
      this.$nextTick(() => {
        if (!this.agentSettingsOpen) {
          const input = document.querySelector('.agent-modal .agent-message-input');
          if (input) input.focus();
        }
      });
      await Promise.all([
        this.loadAgentConfig(),
        this.loadAgentMessages(),
        this.loadAgentLocalSessions()
      ]);
      this.scrollAgentMessagesToBottom();
    },

    closeAgentModal() {
      this.agentModalOpen = false;
    },

    async loadAgentLocalSessions() {
      this.agentLocalSessionsLoading = true;
      try {
        const res = await fetch('/api/agent/sessions');
        if (!res.ok) return;
        const data = await res.json();
        this.agentLocalSessions = Array.isArray(data.sessions) ? data.sessions : [];
        this.agentAgyAvailable = Boolean(data.agyAvailable);
        this.agentClaudeAvailable = Boolean(data.claudeAvailable);
      } catch (err) {
        console.error('Error discovering local agent sessions:', err);
      } finally {
        this.agentLocalSessionsLoading = false;
      }
    },

    isLocalSessionConnected(sess) {
      if (!sess || this.agentConfig.provider !== 'local') return false;
      return this.agentConfig.sessionHarness === sess.harness && this.agentConfig.sessionId === sess.id;
    },

    async connectLocalSession(sess) {
      if (!sess || !sess.id || !sess.harness) return;
      this.agentError = '';
      try {
        const res = await fetch('/api/agent/config', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            provider: 'local',
            model: this.agentConfigForm.model,
            baseUrl: this.agentConfigForm.baseUrl,
            cliCommand: this.agentConfigForm.cliCommand,
            sessionHarness: sess.harness,
            sessionId: sess.id,
            sessionTitle: sess.title || sess.id
          })
        });
        const data = await res.json();
        if (!res.ok) {
          this.agentError = data.error || 'Failed to connect to local session';
          return;
        }
        this.applyAgentConfigResponse(data);
        this.showToast(`Connected to ${sess.harness} · ${sess.title || sess.id.slice(0, 8)}`);
      } catch (err) {
        this.agentError = 'Failed to connect to local session';
        console.error('Error connecting local session:', err);
      }
    },

    formatSessionAge(ts) {
      if (!ts) return '';
      try {
        const d = new Date(ts);
        if (isNaN(d.getTime()) || d.getFullYear() < 2000) return '';
        const diffSec = Math.max(0, Math.floor((Date.now() - d.getTime()) / 1000));
        if (diffSec < 60) return 'just now';
        const diffMin = Math.floor(diffSec / 60);
        if (diffMin < 60) return `${diffMin}m ago`;
        const diffHr = Math.floor(diffMin / 60);
        if (diffHr < 24) return `${diffHr}h ago`;
        const diffDays = Math.floor(diffHr / 24);
        return `${diffDays}d ago`;
      } catch {
        return '';
      }
    },

    applyAgentConfigResponse(cfg) {
      this.agentConfig = {
        provider: cfg.provider || 'anthropic',
        model: cfg.model || '',
        baseUrl: cfg.baseUrl || '',
        cliCommand: cfg.cliCommand || 'claude -p',
        hasApiKey: Boolean(cfg.hasApiKey),
        envKeySet: Boolean(cfg.envKeySet),
        sessionHarness: cfg.sessionHarness || '',
        sessionId: cfg.sessionId || '',
        sessionTitle: cfg.sessionTitle || ''
      };
      this.agentConfigForm = {
        provider: this.agentConfig.provider,
        model: this.agentConfig.model,
        baseUrl: this.agentConfig.baseUrl,
        cliCommand: this.agentConfig.cliCommand,
        apiKey: '',
        sessionHarness: this.agentConfig.sessionHarness,
        sessionId: this.agentConfig.sessionId,
        sessionTitle: this.agentConfig.sessionTitle
      };
    },

    async loadAgentConfig() {
      try {
        const res = await fetch('/api/agent/config');
        if (!res.ok) return;
        const cfg = await res.json();
        this.applyAgentConfigResponse(cfg);
      } catch (err) {
        console.error('Error loading agent config:', err);
      }
    },

    async loadAgentMessages() {
      try {
        const res = await fetch('/api/agent/messages');
        if (!res.ok) return;
        const data = await res.json();
        this.agentMessages = Array.isArray(data.messages) ? data.messages : [];
      } catch (err) {
        console.error('Error loading agent messages:', err);
      }
    },

    onAgentProviderChange() {
      const p = this.agentConfigForm.provider;
      if (p === 'anthropic') {
        if (!this.agentConfigForm.model || this.agentConfigForm.model === 'gpt-4o') {
          this.agentConfigForm.model = 'claude-sonnet-4-20250514';
        }
        if (!this.agentConfigForm.baseUrl || this.agentConfigForm.baseUrl === 'https://api.openai.com') {
          this.agentConfigForm.baseUrl = 'https://api.anthropic.com';
        }
      } else if (p === 'openai') {
        if (!this.agentConfigForm.model || this.agentConfigForm.model === 'claude-sonnet-4-20250514') {
          this.agentConfigForm.model = 'gpt-4o';
        }
        if (!this.agentConfigForm.baseUrl || this.agentConfigForm.baseUrl === 'https://api.anthropic.com') {
          this.agentConfigForm.baseUrl = 'https://api.openai.com';
        }
      } else if (p === 'cli') {
        if (!this.agentConfigForm.cliCommand) {
          this.agentConfigForm.cliCommand = 'claude -p';
        }
      }
    },

    async saveAgentConfig() {
      this.agentSavingConfig = true;
      this.agentError = '';
      try {
        const res = await fetch('/api/agent/config', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            provider: this.agentConfigForm.provider,
            model: this.agentConfigForm.model,
            baseUrl: this.agentConfigForm.baseUrl,
            cliCommand: this.agentConfigForm.cliCommand,
            apiKey: this.agentConfigForm.apiKey,
            sessionHarness: this.agentConfigForm.sessionHarness,
            sessionId: this.agentConfigForm.sessionId,
            sessionTitle: this.agentConfigForm.sessionTitle
          })
        });
        const data = await res.json();
        if (!res.ok) {
          this.agentError = data.error || 'Failed to save agent settings';
          return;
        }
        this.applyAgentConfigResponse(data);
        this.agentSettingsOpen = false;
        this.showToast('Agent settings saved');
      } catch (err) {
        this.agentError = 'Failed to save agent settings';
        console.error('Error saving agent config:', err);
      } finally {
        this.agentSavingConfig = false;
      }
    },

    async clearAgentApiKey() {
      this.agentSavingConfig = true;
      this.agentError = '';
      try {
        const res = await fetch('/api/agent/config', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            provider: this.agentConfigForm.provider,
            model: this.agentConfigForm.model,
            baseUrl: this.agentConfigForm.baseUrl,
            cliCommand: this.agentConfigForm.cliCommand,
            clearApiKey: true
          })
        });
        const data = await res.json();
        if (res.ok) {
          this.agentConfig.hasApiKey = Boolean(data.hasApiKey);
          this.agentConfig.envKeySet = Boolean(data.envKeySet);
          this.agentConfigForm.apiKey = '';
          this.showToast('Saved API key cleared');
        }
      } catch (err) {
        this.agentError = 'Failed to clear API key';
      } finally {
        this.agentSavingConfig = false;
      }
    },

    async sendAgentMessage(forceIncludeComments = null) {
      if (this.agentSending) return;
      const includeComments = forceIncludeComments !== null ? forceIncludeComments : this.agentIncludeComments;
      const message = this.agentDraft.trim();
      if (!message && !(includeComments && this.comments.length > 0)) {
        return;
      }

      this.agentSending = true;
      this.agentError = '';
      this.scrollAgentMessagesToBottom();

      try {
        const payload = {
          message,
          includeComments
        };
        if (this.agentConfig.provider === 'local' && this.agentConfig.sessionHarness && this.agentConfig.sessionId) {
          payload.sessionHarness = this.agentConfig.sessionHarness;
          payload.sessionId = this.agentConfig.sessionId;
        }
        const res = await fetch('/api/agent/send', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });
        const data = await res.json();
        if (!res.ok) {
          this.agentError = data.error || 'Agent request failed';
          return;
        }
        this.agentMessages = Array.isArray(data.messages) ? data.messages : this.agentMessages;
        this.agentDraft = '';
        this.scrollAgentMessagesToBottom();
      } catch (err) {
        this.agentError = 'Failed to communicate with agent';
        console.error('Error sending agent message:', err);
      } finally {
        this.agentSending = false;
      }
    },

    async sendReviewCommentsToAgent() {
      await this.sendAgentMessage(true);
    },

    async clearAgentMessages() {
      if (this.agentSending) return;
      this.agentError = '';
      try {
        const res = await fetch('/api/agent/messages', { method: 'DELETE' });
        if (res.ok) {
          this.agentMessages = [];
          this.showToast('Agent chat cleared');
        }
      } catch (err) {
        this.agentError = 'Failed to clear agent chat';
      }
    },

    scrollAgentMessagesToBottom() {
      this.$nextTick(() => {
        const el = document.getElementById('agent-messages-list');
        if (el) {
          el.scrollTop = el.scrollHeight;
        }
      });
    },

    formatAgentTimestamp(ts) {
      if (!ts) return '';
      try {
        const d = new Date(ts);
        if (isNaN(d.getTime())) return '';
        return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
      } catch (_) {
        return '';
      }
    },

    formatAgentMessage(content) {
      if (!content) return '';
      const segments = String(content).split(/(```[\s\S]*?```)/g);
      return segments.map(seg => {
        if (seg.startsWith('```') && seg.endsWith('```') && seg.length >= 6) {
          const inner = seg.slice(3, -3);
          const firstNewline = inner.indexOf('\n');
          const code = firstNewline >= 0 ? inner.slice(firstNewline + 1) : inner;
          return `<pre class="agent-code-block"><code>${escapeHtml(code.replace(/\n$/, ''))}</code></pre>`;
        }
        let html = escapeHtml(seg);
        html = html.replace(/`([^`\n]+)`/g, '<code class="agent-inline-code">$1</code>');
        return `<span class="agent-text-segment">${html}</span>`;
      }).join('');
    },

    setupLspListeners() {
      if (this._lspListenersBound) return;
      this._lspListenersBound = true;

      const viewer = document.getElementById('diff-viewer');
      if (viewer) {
        viewer.addEventListener('mousemove', (e) => {
          const pos = this.extractCodePositionFromEvent(e);
          if (pos) {
            this.lspCursor = {
              file: pos.file,
              line: pos.line,
              character: pos.character,
              symbol: pos.symbol,
              x: pos.x,
              y: pos.y
            };
          }
        });

        viewer.addEventListener('click', (e) => {
          const pos = this.extractCodePositionFromEvent(e);
          if (pos) {
            this.lspCursor = {
              file: pos.file,
              line: pos.line,
              character: pos.character,
              symbol: pos.symbol,
              x: pos.x,
              y: pos.y
            };
            this.setCodeCursor(pos.row, pos.codeCtn, pos.file, pos.line, pos.character);
          }
          if (!(e.altKey || e.ctrlKey || e.metaKey)) return;
          if (!pos) return;
          e.preventDefault();
          e.stopPropagation();
          this.inspectSymbolAt(pos.file, pos.line, pos.character, pos.symbol, pos.x, pos.y);
        });

        viewer.addEventListener('scroll', () => {
          if (this.codeCursor) {
            this.repositionCodeCursorMarker();
          }
        }, { capture: true, passive: true });
      }

      window.addEventListener('resize', () => {
        if (this.codeCursor) {
          this.repositionCodeCursorMarker();
        }
      });

      document.addEventListener('click', (e) => {
        if (!this.lspPopover.open) return;
        if (e.target && e.target.closest && e.target.closest('.lsp-popover')) return;
        this.closeLspPopover();
      });
    },

    setCodeCursor(row, codeCtn, file, line, character, options = {}) {
      if (!row || !codeCtn || !file || !line) return;
      if (activeCodeCursorRow && activeCodeCursorRow !== row) {
        activeCodeCursorRow.classList.remove('lsp-cursor-line');
      }
      const fullText = codeCtn.textContent || '';
      const maxChar = fullText.length > 0 ? fullText.length - 1 : 0;
      const clampedChar = Math.max(0, Math.min(maxChar, character || 0));
      const symbol = extractIdentifierAt(fullText, clampedChar);

      activeCodeCursorRow = row;
      activeCodeCursorCtn = codeCtn;
      row.classList.add('lsp-cursor-line');

      if (!options.preserveDesiredCol) {
        this.codeCursorDesiredCol = clampedChar;
      }

      this.codeCursor = {
        file,
        line,
        character: clampedChar,
        symbol
      };

      if (options.scrollIntoView) {
        const rect = row.getBoundingClientRect();
        const headerHeight = parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--top-header-height')) || 64;
        const bottomMargin = 64;
        if (rect.top < headerHeight + 8 || rect.bottom > (window.innerHeight - bottomMargin)) {
          row.scrollIntoView({ behavior: 'auto', block: 'nearest' });
          requestAnimationFrame(() => {
            if (activeCodeCursorRow === row && activeCodeCursorCtn === codeCtn) {
              this.repositionCodeCursorMarker();
            }
          });
        }
      }

      this.repositionCodeCursorMarker();
      if (!options.skipUrlSync) {
        this.syncHistoryState('replace');
      }
    },

    clearCodeCursor(options = {}) {
      if (activeCodeCursorRow) {
        activeCodeCursorRow.classList.remove('lsp-cursor-line');
      }
      const viewer = document.getElementById('diff-viewer');
      if (viewer) {
        viewer.querySelectorAll('tr.lsp-cursor-line').forEach(tr => tr.classList.remove('lsp-cursor-line'));
        const marker = viewer.querySelector('.lsp-cursor-marker');
        if (marker) marker.remove();
      }
      activeCodeCursorRow = null;
      activeCodeCursorCtn = null;
      this.codeCursor = null;
      this.codeCursorDesiredCol = 0;
      if (options && options.syncUrl) {
        this.syncHistoryState('replace', { line: 0, col: 0 });
      }
    },

    repositionCodeCursorMarker() {
      const viewer = document.getElementById('diff-viewer');
      if (!viewer) return;
      let marker = viewer.querySelector('.lsp-cursor-marker');
      if (!this.codeCursor || !activeCodeCursorCtn || !viewer.contains(activeCodeCursorCtn)) {
        if (marker) marker.remove();
        return;
      }

      const rect = getCharacterRect(activeCodeCursorCtn, this.codeCursor.character);
      if (!rect) {
        if (marker) marker.remove();
        return;
      }

      if (!marker) {
        marker = document.createElement('div');
        marker.className = 'lsp-cursor-marker';
        marker.setAttribute('aria-hidden', 'true');
        const caret = document.createElement('span');
        caret.className = 'lsp-cursor-caret';
        marker.appendChild(caret);
        viewer.appendChild(marker);
      }

      const viewerRect = viewer.getBoundingClientRect();
      const left = Math.round(rect.left - viewerRect.left + viewer.scrollLeft);
      const top = Math.round(rect.top - viewerRect.top + viewer.scrollTop);
      const width = Math.max(8, Math.round(rect.width || 8));
      const height = Math.max(16, Math.round(rect.height || 18));

      marker.style.left = `${left}px`;
      marker.style.top = `${top}px`;
      marker.style.width = `${width}px`;
      marker.style.height = `${height}px`;
    },

    moveCodeCursor(direction) {
      if (!this.codeCursor || !activeCodeCursorRow || !activeCodeCursorCtn || !document.contains(activeCodeCursorRow)) {
        return false;
      }

      if (direction === 'ArrowLeft') {
        const nextChar = Math.max(0, this.codeCursor.character - 1);
        this.setCodeCursor(activeCodeCursorRow, activeCodeCursorCtn, this.codeCursor.file, this.codeCursor.line, nextChar);
        return true;
      }

      if (direction === 'ArrowRight') {
        const text = activeCodeCursorCtn.textContent || '';
        const maxChar = text.length > 0 ? text.length - 1 : 0;
        const nextChar = Math.min(maxChar, this.codeCursor.character + 1);
        this.setCodeCursor(activeCodeCursorRow, activeCodeCursorCtn, this.codeCursor.file, this.codeCursor.line, nextChar);
        return true;
      }

      if (direction === 'ArrowUp' || direction === 'ArrowDown') {
        return this.moveCodeCursorVertical(direction === 'ArrowDown' ? 1 : -1);
      }

      return false;
    },

    moveCodeCursorVertical(delta) {
      if (!this.codeCursor || !activeCodeCursorRow || !document.contains(activeCodeCursorRow)) {
        return false;
      }

      if (this.diffMode === 'codebase') {
        const wrapper = activeCodeCursorRow.closest('.d2h-file-wrapper');
        if (!wrapper) return false;
        const rows = Array.from(wrapper.querySelectorAll('tr')).filter(isSelectableCodeRow);
        const idx = rows.indexOf(activeCodeCursorRow);
        if (idx === -1) return false;
        const nextIdx = idx + delta;
        if (nextIdx >= 0 && nextIdx < rows.length) {
          const nextRow = rows[nextIdx];
          const nextCtn = nextRow.querySelector('.d2h-code-line-ctn');
          const nextLineCell = nextRow.querySelector('.d2h-code-linenumber, .d2h-code-side-linenumber');
          const nextLine = extractLineNumber(nextLineCell);
          if (!nextCtn || !nextLine) return false;
          const nextText = nextCtn.textContent || '';
          const nextMax = nextText.length > 0 ? nextText.length - 1 : 0;
          const nextChar = Math.min(this.codeCursorDesiredCol, nextMax);
          this.setCodeCursor(nextRow, nextCtn, this.codeCursor.file, nextLine, nextChar, {
            preserveDesiredCol: true,
            scrollIntoView: true
          });
          return true;
        }

        const paths = this.visibleFilePaths;
        const fileIdx = paths.indexOf(this.activeFile);
        if (fileIdx === -1) return true;
        const binaryMap = new Map((this.filesList || []).map(f => [f.path, Boolean(f.isBinary)]));
        let targetFile = '';
        for (let i = fileIdx + delta; i >= 0 && i < paths.length; i += delta) {
          const candidate = paths[i];
          if (!binaryMap.get(candidate)) {
            targetFile = candidate;
            break;
          }
        }
        if (!targetFile || this._crossingCodebaseFile) return true;

        const desiredCol = this.codeCursorDesiredCol;
        const targetLine = delta > 0 ? 1 : -1;
        this._crossingCodebaseFile = true;
        this.openCodebaseFile(targetFile, targetLine, {
          placeCursor: true,
          targetCharacter: desiredCol,
          preserveDesiredCol: true,
          noFlash: true
        }).finally(() => {
          this._crossingCodebaseFile = false;
        });
        return true;
      }

      const activeWrapper = activeCodeCursorRow.closest('.d2h-file-wrapper');
      const activeSideDiff = activeCodeCursorRow.closest('.d2h-file-side-diff');
      let preferredPaneIdx = -1;
      if (activeWrapper && activeSideDiff) {
        const activeSideDiffs = Array.from(activeWrapper.querySelectorAll('.d2h-file-side-diff'));
        preferredPaneIdx = activeSideDiffs.indexOf(activeSideDiff);
      }

      const wrappers = Array.from(document.querySelectorAll('#diff-viewer .d2h-file-wrapper')).filter((w) => {
        if (w.classList.contains('filter-hidden') || w.classList.contains('is-viewed')) return false;
        const body = w.querySelector('.d2h-file-diff, .d2h-files-diff');
        if (body && body.classList.contains('d2h-d-none')) return false;
        return true;
      });

      const allEntries = [];
      for (const wrapper of wrappers) {
        const filePath = wrapper.getAttribute('data-file-path') ||
          (wrapper.querySelector('.d2h-file-name') ? wrapper.querySelector('.d2h-file-name').textContent.trim() : '');
        if (!filePath) continue;

        const sideDiffs = wrapper.querySelectorAll('.d2h-file-side-diff');
        let rows = [];
        if (sideDiffs.length >= 2) {
          const primaryIdx = preferredPaneIdx === 0 ? 0 : 1;
          const fallbackIdx = primaryIdx === 0 ? 1 : 0;
          rows = Array.from(sideDiffs[primaryIdx].querySelectorAll('tr')).filter(isSelectableCodeRow);
          if (!rows.length) {
            rows = Array.from(sideDiffs[fallbackIdx].querySelectorAll('tr')).filter(isSelectableCodeRow);
          }
        } else {
          rows = Array.from(wrapper.querySelectorAll('tr')).filter(isSelectableCodeRow);
        }

        for (const row of rows) {
          allEntries.push({ row, file: filePath });
        }
      }

      const idx = allEntries.findIndex(entry => entry.row === activeCodeCursorRow);
      if (idx === -1) return false;
      const nextIdx = Math.max(0, Math.min(allEntries.length - 1, idx + delta));
      const nextEntry = allEntries[nextIdx];
      const nextRow = nextEntry.row;
      const nextCtn = nextRow.querySelector('.d2h-code-line-ctn');
      const nextLineCell = nextRow.querySelector('.d2h-code-linenumber, .d2h-code-side-linenumber');
      const nextLine = extractLineNumber(nextLineCell);
      if (!nextCtn || !nextLine) return false;

      if (nextEntry.file !== this.codeCursor.file) {
        this.activeFile = nextEntry.file;
        this.scrollSpyPausedUntil = Date.now() + 350;
      }

      const nextText = nextCtn.textContent || '';
      const nextMax = nextText.length > 0 ? nextText.length - 1 : 0;
      const nextChar = Math.min(this.codeCursorDesiredCol, nextMax);
      this.setCodeCursor(nextRow, nextCtn, nextEntry.file, nextLine, nextChar, {
        preserveDesiredCol: true,
        scrollIntoView: true
      });
      return true;
    },

    clearLspPollTimer() {
      if (this.lspPollTimer) {
        clearTimeout(this.lspPollTimer);
        this.lspPollTimer = null;
      }
    },

    scheduleLspPoll() {
      this.clearLspPollTimer();
      this.lspPollTimer = setTimeout(() => {
        this.lspPollTimer = null;
        this.loadLspStatus(true);
      }, 750);
    },

    async loadLspStatus(silent = false) {
      if (!silent) {
        this.lspStatusLoading = true;
      }
      try {
        const res = await fetch('/api/lsp/status');
        if (res.ok) {
          const data = await res.json();
          this.lspStatus = {
            masonBinDir: data.masonBinDir || '',
            masonBinFound: Boolean(data.masonBinFound),
            servers: Array.isArray(data.servers) ? data.servers : []
          };
          if (this.lspStartingCount > 0) {
            this.scheduleLspPoll();
          } else {
            this.clearLspPollTimer();
          }
        }
      } catch (err) {
        console.error('Error loading LSP status:', err);
      } finally {
        if (!silent) {
          this.lspStatusLoading = false;
        }
      }
    },

    async openLspModal() {
      this.lspModalOpen = true;
      await this.loadLspStatus();
    },

    closeLspModal() {
      this.lspModalOpen = false;
      if (this.lspStartingCount === 0) {
        this.clearLspPollTimer();
      }
    },

    closeLspPopover() {
      this.lspPopover.open = false;
    },

    clampPopoverPosition(clientX, clientY) {
      const popWidth = 420;
      const popHeight = 260;
      const margin = 12;
      const vw = window.innerWidth || 1280;
      const vh = window.innerHeight || 800;
      let x = clientX + 12;
      let y = clientY + 16;
      if (x + popWidth > vw - margin) {
        x = Math.max(margin, vw - popWidth - margin);
      }
      if (y + popHeight > vh - margin) {
        y = Math.max(margin, clientY - popHeight - 12);
      }
      return { x: Math.round(x), y: Math.round(y) };
    },

    reclampLspPopover() {
      if (!this.lspPopover.open) return;
      const clampNow = () => {
        if (!this.lspPopover.open) return;
        const el = document.querySelector('.lsp-popover');
        if (!el) return;
        const rect = el.getBoundingClientRect();
        const margin = 12;
        const vw = window.innerWidth || 1280;
        const vh = window.innerHeight || 800;
        const maxX = Math.max(margin, vw - rect.width - margin);
        const maxY = Math.max(margin, vh - rect.height - margin);
        const nextX = Math.round(Math.max(margin, Math.min(this.lspPopover.x, maxX)));
        const nextY = Math.round(Math.max(margin, Math.min(this.lspPopover.y, maxY)));
        if (nextX !== this.lspPopover.x) this.lspPopover.x = nextX;
        if (nextY !== this.lspPopover.y) this.lspPopover.y = nextY;
      };
      this.$nextTick(() => {
        clampNow();
        if (typeof window.requestAnimationFrame === 'function') {
          window.requestAnimationFrame(clampNow);
        }
      });
    },

    extractCodePositionFromEvent(e) {
      const target = e.target;
      if (!target || !target.closest) return null;
      if (target.closest('.d2h-code-linenumber, .d2h-code-side-linenumber, .inline-comment-box, .existing-comment-card, .inline-agent-qa-card, button, input, textarea, select')) {
        return null;
      }
      const codeLineEl = target.closest('.d2h-code-line, .d2h-code-side-line, .codebase-code-line');
      if (!codeLineEl) return null;

      const row = codeLineEl.closest('tr');
      const fileEl = codeLineEl.closest('.d2h-file-wrapper');
      if (!row || !fileEl) return null;

      const filePath = fileEl.getAttribute('data-file-path') ||
        (fileEl.querySelector('.d2h-file-name') ? fileEl.querySelector('.d2h-file-name').textContent.trim() : '');
      if (!filePath) return null;

      const lineCell = row.querySelector('.d2h-code-linenumber, .d2h-code-side-linenumber');
      const lineNum = extractLineNumber(lineCell);
      if (!lineNum) return null;

      const codeCtn = codeLineEl.querySelector('.d2h-code-line-ctn') || codeLineEl;
      const { character, symbol } = computeCharacterOffset(codeCtn, e.clientX, e.clientY);

      return {
        file: filePath,
        line: lineNum,
        character,
        symbol,
        x: e.clientX,
        y: e.clientY,
        row,
        codeCtn
      };
    },

    getActiveLspTarget() {
      if (this.codeCursor && this.codeCursor.file && this.codeCursor.line > 0) {
        let x = Math.round((window.innerWidth || 1280) / 2);
        let y = Math.round((window.innerHeight || 800) / 3);
        const marker = document.querySelector('#diff-viewer .lsp-cursor-marker');
        if (marker) {
          const rect = marker.getBoundingClientRect();
          if (rect.width > 0 || rect.height > 0) {
            x = Math.round(rect.left);
            y = Math.round(rect.bottom);
          }
        } else if (activeCodeCursorCtn && document.contains(activeCodeCursorCtn)) {
          const rect = activeCodeCursorCtn.getBoundingClientRect();
          x = Math.round(rect.left + 24);
          y = Math.round(rect.bottom);
        }
        return {
          file: this.codeCursor.file,
          line: this.codeCursor.line,
          character: this.codeCursor.character,
          symbol: this.codeCursor.symbol,
          x,
          y
        };
      }
      if (this.lspCursor && this.lspCursor.file && this.lspCursor.line > 0) {
        return this.lspCursor;
      }
      if (this.lspPopover.open && this.lspPopover.file && this.lspPopover.line > 0) {
        return {
          file: this.lspPopover.file,
          line: this.lspPopover.line,
          character: this.lspPopover.character,
          symbol: this.lspPopover.symbol,
          x: this.lspPopover.x,
          y: this.lspPopover.y
        };
      }
      return null;
    },

    triggerLspHoverFromCursor() {
      const target = this.getActiveLspTarget();
      if (!target) {
        this.showToast('Click or hover over a symbol in code and press K');
        return;
      }
      this.inspectSymbolAt(target.file, target.line, target.character, target.symbol, target.x, target.y);
    },

    async triggerLspDefinitionFromCursor(kind, peekOnly = false) {
      const target = this.getActiveLspTarget();
      if (!target) {
        const hintKey = peekOnly ? 'gP' : (kind === 'type-definition' ? 'gy' : 'gd');
        this.showToast(`Click or hover over a symbol in code and press ${hintKey}`);
        return;
      }

      const pos = this.clampPopoverPosition(target.x, target.y);
      const endpoint = kind === 'type-definition' ? '/api/lsp/type-definition' : '/api/lsp/definition';
      const label = peekOnly ? 'Peek Definition' : (kind === 'type-definition' ? 'Type Definitions' : 'Definitions');

      try {
        const res = await fetch(endpoint, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            file: target.file,
            line: target.line,
            character: target.character
          })
        });
        const data = await res.json();
        const locs = Array.isArray(data.locations) ? data.locations : [];

        if (!peekOnly && locs.length === 1 && locs[0].inRepo) {
          this.closeLspPopover();
          await this.navigateToLspLocation(locs[0]);
          return;
        }

        this.lspPopover = {
          open: true,
          loading: false,
          locationsLoading: false,
          x: pos.x,
          y: pos.y,
          file: target.file,
          line: target.line,
          character: target.character,
          symbol: target.symbol,
          language: data.language || '',
          server: data.server || '',
          available: data.available !== false,
          contents: '',
          error: data.error || '',
          locations: locs,
          locationsLabel: label,
          locationsMessage: (!data.error && locs.length === 0) ? `No ${kind === 'type-definition' ? 'type definition' : 'definition'} found.` : ''
        };
        this.reclampLspPopover();
      } catch (err) {
        console.error('Error querying LSP definition:', err);
        this.showToast('Failed to query language server');
      }
    },

    async inspectSymbolAt(file, line, character, symbol, clientX, clientY) {
      const pos = this.clampPopoverPosition(clientX, clientY);
      this.lspPopover = {
        open: true,
        loading: true,
        locationsLoading: false,
        x: pos.x,
        y: pos.y,
        file,
        line,
        character,
        symbol: symbol || '',
        language: '',
        server: '',
        available: true,
        contents: '',
        error: '',
        locations: [],
        locationsLabel: '',
        locationsMessage: ''
      };
      this.reclampLspPopover();

      try {
        const res = await fetch('/api/lsp/hover', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ file, line, character })
        });
        const data = await res.json();
        if (!this.lspPopover.open || this.lspPopover.file !== file || this.lspPopover.line !== line) {
          return;
        }
        this.lspPopover.loading = false;
        this.lspPopover.language = data.language || '';
        this.lspPopover.server = data.server || '';
        this.lspPopover.available = data.available !== false;
        this.lspPopover.contents = data.contents || '';
        this.lspPopover.error = data.error || '';
        this.reclampLspPopover();
        this.loadLspStatus();
      } catch (err) {
        console.error('Error querying LSP hover:', err);
        this.lspPopover.loading = false;
        this.lspPopover.error = 'Failed to query language server';
        this.reclampLspPopover();
      }
    },

    async queryLspLocations(kind) {
      if (!this.lspPopover.open) return;
      const endpoint = kind === 'type-definition' ? '/api/lsp/type-definition' : '/api/lsp/definition';
      const label = kind === 'type-definition' ? 'Type Definitions' : 'Definitions';

      this.lspPopover.locationsLoading = true;
      this.lspPopover.locationsMessage = '';
      this.lspPopover.locations = [];
      this.lspPopover.locationsLabel = label;

      try {
        const res = await fetch(endpoint, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            file: this.lspPopover.file,
            line: this.lspPopover.line,
            character: this.lspPopover.character
          })
        });
        const data = await res.json();
        this.lspPopover.locationsLoading = false;
        if (data.error) {
          this.lspPopover.locationsMessage = data.error;
          this.reclampLspPopover();
          return;
        }
        const locs = Array.isArray(data.locations) ? data.locations : [];
        if (locs.length === 0) {
          this.lspPopover.locationsMessage = `No ${kind === 'type-definition' ? 'type definition' : 'definition'} found.`;
          this.reclampLspPopover();
          return;
        }
        if (locs.length === 1 && locs[0].inRepo) {
          this.closeLspPopover();
          await this.navigateToLspLocation(locs[0]);
          return;
        }
        this.lspPopover.locations = locs;
        this.reclampLspPopover();
      } catch (err) {
        console.error('Error querying LSP locations:', err);
        this.lspPopover.locationsLoading = false;
        this.lspPopover.locationsMessage = 'Failed to query language server';
        this.reclampLspPopover();
      }
    },

    async navigateToLspLocation(loc) {
      if (!loc || !loc.file) return;
      if (!loc.inRepo) {
        this.showToast(`Definition is outside repository: ${loc.file}:${loc.line}`);
        return;
      }

      const originOverride = {};
      if (this.codeCursor && this.codeCursor.file && this.codeCursor.line > 0) {
        originOverride.file = this.codeCursor.file;
        originOverride.line = this.codeCursor.line;
        originOverride.col = this.codeCursor.character || 0;
      } else if (this.lspPopover.open && this.lspPopover.file && this.lspPopover.line > 0) {
        originOverride.file = this.lspPopover.file;
        originOverride.line = this.lspPopover.line;
        originOverride.col = this.lspPopover.character || 0;
      } else if (this.lspCursor && this.lspCursor.file && this.lspCursor.line > 0) {
        originOverride.file = this.lspCursor.file;
        originOverride.line = this.lspCursor.line;
        originOverride.col = this.lspCursor.character || 0;
      }
      this.syncHistoryState('replace', originOverride);

      this.closeLspPopover();
      this.clearCodeCursor();

      const targetChar = typeof loc.character === 'number' && loc.character >= 0 ? loc.character : 0;

      if (this.diffMode !== 'codebase') {
        if (this.focusDiffLocation(loc.file, loc.line, targetChar, { placeCursor: true, skipUrlSync: true })) {
          this.syncHistoryState('push');
          return;
        }

        this.userChangedDiffMode = true;
        this.diffMode = 'codebase';
        this.activeFile = loc.file;
        this.saveConfig();
        await this.loadCodebaseFiles({
          targetFile: loc.file,
          targetLine: loc.line,
          targetCharacter: targetChar,
          placeCursor: true,
          skipUrlSync: true
        });
        this.syncHistoryState('push');
        return;
      }

      await this.openCodebaseFile(loc.file, loc.line, { placeCursor: true, targetCharacter: targetChar, skipUrlSync: true });
      this.syncHistoryState('push');
    },

    formatLspHover(contents) {
      if (!contents) return '';
      const parts = [];
      const regex = /```([a-zA-Z0-9_+-]*)\n?([\s\S]*?)```/g;
      let lastIndex = 0;
      let match;
      while ((match = regex.exec(contents)) !== null) {
        if (match.index > lastIndex) {
          const textSegment = contents.slice(lastIndex, match.index).trim();
          if (textSegment) {
            parts.push(`<div class="lsp-hover-text">${formatInlineMarkdown(textSegment)}</div>`);
          }
        }
        const codeText = match[2].replace(/\n$/, '');
        parts.push(`<pre class="lsp-hover-code"><code>${escapeHtml(codeText)}</code></pre>`);
        lastIndex = regex.lastIndex;
      }
      if (lastIndex < contents.length) {
        const tail = contents.slice(lastIndex).trim();
        if (tail) {
          parts.push(`<div class="lsp-hover-text">${formatInlineMarkdown(tail)}</div>`);
        }
      }
      return parts.join('');
    }
  };
}

function computeProjectName(repoRoot) {
  if (!repoRoot) return '';
  const cleaned = String(repoRoot).replace(/[\\/]+$/, '');
  if (!cleaned) return '';
  const parts = cleaned.split(/[\\/]/);
  return parts[parts.length - 1] || '';
}

function getCharacterRect(codeCtn, offset) {
  if (!codeCtn) return null;
  const walker = document.createTreeWalker(codeCtn, NodeFilter.SHOW_TEXT, null);
  const textNodes = [];
  let n = walker.nextNode();
  while (n) {
    if (n.nodeValue && n.nodeValue.length > 0) {
      textNodes.push(n);
    }
    n = walker.nextNode();
  }

  if (textNodes.length > 0) {
    let acc = 0;
    for (let i = 0; i < textNodes.length; i++) {
      const node = textNodes[i];
      const len = node.nodeValue.length;
      if (offset < acc + len) {
        const localStart = Math.max(0, offset - acc);
        const range = document.createRange();
        range.setStart(node, localStart);
        range.setEnd(node, Math.min(len, localStart + 1));
        const rects = range.getClientRects();
        const rect = rects.length > 0 ? rects[0] : range.getBoundingClientRect();
        if (rect && (rect.width > 0 || rect.height > 0)) {
          return rect;
        }
      }
      acc += len;
    }

    const lastNode = textNodes[textNodes.length - 1];
    const range = document.createRange();
    const lastLen = lastNode.nodeValue.length;
    range.setStart(lastNode, Math.max(0, lastLen - 1));
    range.setEnd(lastNode, lastLen);
    const rects = range.getClientRects();
    const rect = rects.length > 0 ? rects[rects.length - 1] : range.getBoundingClientRect();
    if (rect && (rect.width > 0 || rect.height > 0)) {
      return { left: rect.right, top: rect.top, width: 8, height: rect.height };
    }
  }

  const ctnRect = codeCtn.getBoundingClientRect();
  if (ctnRect && (ctnRect.width > 0 || ctnRect.height > 0)) {
    return { left: ctnRect.left, top: ctnRect.top, width: 8, height: Math.max(16, ctnRect.height) };
  }
  return null;
}

function formatInlineMarkdown(text) {
  return escapeHtml(text)
    .replace(/`([^`\n]+)`/g, '<code class="lsp-inline-code">$1</code>')
    .replace(/\n/g, '<br>');
}

function computeCharacterOffset(codeCtn, clientX, clientY) {
  const fullText = codeCtn.textContent || '';
  let offset = 0;
  let resolved = false;

  let caretNode = null;
  let caretOffset = 0;
  if (typeof document.caretRangeFromPoint === 'function') {
    const range = document.caretRangeFromPoint(clientX, clientY);
    if (range) {
      caretNode = range.startContainer;
      caretOffset = range.startOffset;
    }
  } else if (typeof document.caretPositionFromPoint === 'function') {
    const pos = document.caretPositionFromPoint(clientX, clientY);
    if (pos) {
      caretNode = pos.offsetNode;
      caretOffset = pos.offset;
    }
  }

  if (caretNode && codeCtn.contains(caretNode)) {
    const walker = document.createTreeWalker(codeCtn, NodeFilter.SHOW_TEXT, null);
    let current = walker.nextNode();
    let acc = 0;
    while (current) {
      if (current === caretNode) {
        offset = acc + caretOffset;
        resolved = true;
        break;
      }
      acc += current.nodeValue ? current.nodeValue.length : 0;
      current = walker.nextNode();
    }
  }

  if (!resolved) {
    const firstIdent = fullText.search(/[A-Za-z_$]/);
    offset = firstIdent >= 0 ? firstIdent : 0;
  }

  if (offset > fullText.length) {
    offset = fullText.length;
  }

  const symbol = extractIdentifierAt(fullText, offset);
  return { character: offset, symbol };
}

function extractIdentifierAt(text, offset) {
  if (!text) return '';
  const isIdent = (ch) => /[A-Za-z0-9_$]/.test(ch);
  let pos = offset;
  if (pos >= text.length || !isIdent(text[pos])) {
    if (pos > 0 && isIdent(text[pos - 1])) {
      pos = pos - 1;
    } else {
      return '';
    }
  }
  let start = pos;
  while (start > 0 && isIdent(text[start - 1])) start--;
  let end = pos + 1;
  while (end < text.length && isIdent(text[end])) end++;
  return text.slice(start, end);
}

const VALID_DIFF_MODES = new Set(['all', 'unstaged', 'staged', 'branch', 'codebase']);

function parseUrlNavigationState(search) {
  const params = new URLSearchParams(search || '');
  const rawMode = (params.get('mode') || '').trim();
  const hasMode = VALID_DIFF_MODES.has(rawMode);
  const hasRef = params.has('ref');
  const ref = hasRef ? (params.get('ref') || '').trim() : '';
  const file = (params.get('file') || '').trim();
  const hasFile = file.length > 0;
  const parsedLine = parseInt(params.get('line') || '', 10);
  const line = (!isNaN(parsedLine) && parsedLine > 0) ? parsedLine : 0;
  const parsedCol = parseInt(params.get('col') || '', 10);
  const col = (line > 0 && !isNaN(parsedCol) && parsedCol >= 0) ? parsedCol : 0;
  return { hasMode, mode: hasMode ? rawMode : '', hasRef, ref, hasFile, file, line, col };
}

function buildNavigationUrl(state) {
  const params = new URLSearchParams();
  if (state && state.mode && VALID_DIFF_MODES.has(state.mode)) {
    params.set('mode', state.mode);
  }
  if (state && state.ref && state.ref.trim()) {
    params.set('ref', state.ref.trim());
  }
  if (state && state.file) {
    params.set('file', state.file);
  }
  if (state && state.line > 0) {
    params.set('line', String(state.line));
    if (state.col > 0) {
      params.set('col', String(state.col));
    }
  }
  const qs = params.toString();
  const basePath = (typeof window !== 'undefined' && window.location && window.location.pathname) ? window.location.pathname : '/';
  return qs ? `${basePath}?${qs}` : basePath;
}

function isSelectableCodeRow(tr) {
  if (!tr) return false;
  if (tr.classList.contains('inline-comment-row') ||
      tr.classList.contains('inline-comment-spacer-row') ||
      tr.classList.contains('inline-agent-qa-row') ||
      tr.classList.contains('inline-agent-qa-spacer-row') ||
      tr.classList.contains('d2h-bottom-expander-row') ||
      tr.classList.contains('d2h-info') ||
      tr.classList.contains('d2h-emptyplaceholder')) {
    return false;
  }
  const lineCell = tr.querySelector('.d2h-code-linenumber, .d2h-code-side-linenumber');
  if (!lineCell ||
      lineCell.classList.contains('d2h-info') ||
      lineCell.classList.contains('d2h-emptyplaceholder') ||
      lineCell.classList.contains('d2h-code-side-emptyplaceholder')) {
    return false;
  }
  const ctn = tr.querySelector('.d2h-code-line-ctn');
  return Boolean(ctn && extractLineNumber(lineCell));
}

function extractLineNumber(lineEl) {
  if (!lineEl || lineEl.classList.contains('d2h-info') || 
      lineEl.classList.contains('d2h-emptyplaceholder') || 
      lineEl.classList.contains('d2h-code-side-emptyplaceholder')) {
    return null;
  }
  const lineNum2 = lineEl.querySelector('.line-num2');
  if (lineNum2 && lineNum2.textContent.trim()) {
    const val = parseInt(lineNum2.textContent.trim(), 10);
    if (!isNaN(val) && val > 0) return val;
  }
  const lineNum1 = lineEl.querySelector('.line-num1');
  if (lineNum1 && lineNum1.textContent.trim()) {
    const val = parseInt(lineNum1.textContent.trim(), 10);
    if (!isNaN(val) && val > 0) return val;
  }
  const clean = lineEl.textContent.replace(/[^0-9]/g, '').trim();
  const val = parseInt(clean, 10);
  return (!isNaN(val) && val > 0) ? val : null;
}

function escapeHtml(str) {
  if (!str) return '';
  return String(str).replace(/&/g, "&amp;")
                    .replace(/</g, "&lt;")
                    .replace(/>/g, "&gt;")
                    .replace(/"/g, "&quot;")
                    .replace(/'/g, "&#039;");
}

function registerGenericCodeGrammar(hljs) {
  if (!hljs || typeof hljs.registerLanguage !== 'function') return;

  function genericLanguage(hljsInstance) {
    const KEYWORDS = {
      keyword: [
        // Conditionals & branches ("ifs")
        "if", "else", "elif", "elsif", "then", "endif", "switch", "case", "select", "match", "default", "when", "guard",
        // Loops
        "for", "while", "do", "loop", "repeat", "until", "break", "continue", "in", "each", "of",
        // Functions & declarations
        "fn", "func", "function", "def", "sub", "proc", "method", "macro",
        "let", "var", "const", "mut", "pub", "priv", "package", "import", "export", "from", "as", "include", "require", "use", "extern",
        // Control flow & errors
        "return", "yield", "defer", "errdefer", "try", "catch", "finally", "throw", "raise", "panic", "assert",
        // Types & structures
        "struct", "class", "interface", "enum", "type", "union", "trait", "impl", "new", "delete",
        // Modifiers & concurrency
        "async", "await", "comptime", "inline", "volatile", "atomic",
        // Logical
        "and", "or", "not", "xor", "is", "with"
      ],
      literal: [
        "true", "false", "null", "nil", "undefined", "none", "None", "Some", "Ok", "Err", "NaN", "Infinity", "self", "this"
      ],
      type: [
        "int", "i8", "i16", "i32", "i64", "i128", "isize",
        "u8", "u16", "u32", "u64", "u128", "usize",
        "f16", "f32", "f64", "f80", "f128", "float", "double",
        "bool", "boolean", "char", "str", "string", "void", "any", "anytype", "anyerror",
        "byte", "comptime_int", "comptime_float"
      ]
    };

    return {
      name: "Generic Code",
      keywords: KEYWORDS,
      contains: [
        hljsInstance.C_LINE_COMMENT_MODE,
        hljsInstance.HASH_COMMENT_MODE,
        hljsInstance.C_BLOCK_COMMENT_MODE,
        hljsInstance.QUOTE_STRING_MODE,
        hljsInstance.APOS_STRING_MODE,
        { scope: "string", begin: "\\\\\\\\.*$" },
        hljsInstance.C_NUMBER_MODE,
        {
          scope: "title.function.invoke",
          begin: "\\b(?!(?:if|else|elif|elsif|for|while|switch|case|match|catch|return|defer|errdefer|yield)\\b)[a-zA-Z_]\\w*(?=\\s*\\()"
        },
        {
          scope: "variable.constant",
          begin: "\\b[A-Z][A-Z0-9_]{2,}\\b"
        },
        {
          scope: "type",
          begin: "\\b[A-Z][a-zA-Z0-9_]*\\b"
        },
        {
          scope: "property",
          begin: "(?<=\\.)[a-zA-Z_]\\w*\\b"
        }
      ]
    };
  }

  const commonLangs = [
    "plaintext", "generic", "zig", "odin", "v", "nim", "gleam", "mojo",
    "sol", "solidity", "proto", "vue", "svelte", "astro", "hcl", "tf"
  ];
  commonLangs.forEach(lang => {
    try {
      hljs.registerLanguage(lang, genericLanguage);
    } catch (e) {
      // Ignore if already registered
    }
  });
}
