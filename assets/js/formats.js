/*
 * Query formatting
 */
class Formats {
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
        var element = document.getElementById('formats-editor');

        this.editor = CodeMirror.fromTextArea(element, {
            mode: 'yaml',       // Enable YAML syntax highlighting
            lineNumbers: true,  // Show line numbers on the left
            tabSize: 2,         // Standard indentation for YAML
            indentWithTabs: false,
            autoRefresh: true,
            viewportMargin: Infinity
        });
        this.editor.setValue(FORMATS);
        this.editor.save();

        // Automatically refresh CodeMirror whenever its container is resized.
        // Without this check not all YAML lines are displayed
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
        // Button to save formats
        $('.ui.button.save.formats').on('click', (e) => {
            this.save();
        });
    }

    /*
     * Modify formats
     */
    save() {
        const content = this.editor.getValue()

        if (!content) {
            this.admin.modal.error('Can\'t save!', 'Formats content is missing!');
            return;
        }

        this.admin.websocket.send('formats-save', content);
    }
}
