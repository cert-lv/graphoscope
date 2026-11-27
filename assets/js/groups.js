/*
 * Graph nodes styling groups.
 * Will be applied to the JavaScript engine
 */
class Groups {
    constructor(admin) {
        // Pointer to the admin page core
        this.admin = admin;

        // Init Semantic UI dynamic elements
        this.prepareSemantic();

        // Bind Web GUI buttons
        this.bind();
    }

    /*
    * Init Semantic UI dynamic elements
    */
    prepareSemantic() {
        // Initialize CodeMirror on the textarea
        var element = document.getElementById('groups-editor');

        this.editor = CodeMirror.fromTextArea(element, {
            mode: 'yaml',       // Enable JSON syntax highlighting
            lineNumbers: true,  // Show line numbers on the left
            tabSize: 2,         // Standard indentation for JSON
            indentWithTabs: false,
            autoRefresh: true,
            viewportMargin: Infinity
        });
        this.editor.setValue(GROUPS);
        this.editor.save();

        // Automatically refresh CodeMirror whenever its container is resized.
        // Without this check not all JSON lines are displayed
        const wrapper = this.editor.getWrapperElement();
        const resizeObserver = new ResizeObserver(() => {
            this.editor.refresh();
        });

        // Start observing the CodeMirror wrapper element for dimension changes
        resizeObserver.observe(wrapper);
    }

    /*
     * Bind Web GUI buttons
     */
    bind() {
        // Button to save groups
        $('.ui.button.save.groups').on('click', (e) => {
            this.save();
        });
    }

    /*
     * Modify groups
     */
    save() {
        const content = this.editor.getValue()

        if (!content) {
            this.admin.modal.error('Can\'t save!', 'Groups content is missing!');
            return;
        }

        this.admin.websocket.send('groups-save', content);
    }
}
