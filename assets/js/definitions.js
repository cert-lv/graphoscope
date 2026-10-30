/*
 * Definitions management.
 * Administrators can add, edit and delete plugins YAML.
 */
class Definitions {
    constructor(admin) {
        // Pointer to the admin page core
        this.admin = admin;

        // HTML elements for the easier access
        this.definitions = $('.ui.selection.definition.dropdown');
        this.type = $('.ui.selection.definition-type.dropdown');
        this.label = document.getElementById('definition-label');
        this.enable = $('.ui.toggle.definition.enable.checkbox');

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
        var element = document.getElementById('definition-editor');

        this.editor = CodeMirror.fromTextArea(element, {
            mode: 'yaml',       // Enable YAML syntax highlighting
            lineNumbers: true,  // Show line numbers on the left
            tabSize: 2,         // Standard indentation for YAML
            indentWithTabs: false,
            autoRefresh: true,
            viewportMargin: Infinity
        });
        this.editor.save();

        // Automatically refresh CodeMirror whenever its container is resized.
        // Without this check not all YAML lines are displayed
        const wrapper = this.editor.getWrapperElement();
        const resizeObserver = new ResizeObserver(() => {
            this.editor.refresh();
        });

        // Start observing the CodeMirror wrapper element for dimension changes
        resizeObserver.observe(wrapper);

        // Generate dropdown
        this.regenerateDropdown();
    }

    /*
     * Bind Web GUI buttons
     */
    bind() {
        // Access 'this' from 'function()'
        const definitions = this;

        // Button to load dashboard
        this.definitions.dropdown({
            onChange: (value) => {
                if (value) definitions.admin.websocket.send('definition-load', value);
            }
        });

        // Button to save existing definition
        $('.ui.button.save.definition').on('click', (e) => {
            const label = this.definitions.dropdown('get value');
            this.save(label);
        });

        // Button to delete definition
        $('.ui.button.delete.definition').on('click', (e) => {
            this.delete();
        });

        // Button to save as new definition
        $('.ui.button.save-as.definition').on('click', (e) => {
            const label = this.label.value;
            this.save(label);
        });
    }

    /*
     * Display loaded definition.
     * Receives JSON with ID, type, enabled status, content
     */
    loaded(data) {
        const obj = JSON.parse(data);

        this.label.value = '';
        this.type.dropdown('set exactly', obj.type);
        this.editor.setValue(obj.content);

        if (obj.enable) this.enable.checkbox('set checked')
        else this.enable.checkbox('set unchecked');
    }

    /*
     * Sync dropdown content.
     * Receives list of saved definitions
     */
    updated(data) {
        DEFINITIONS = JSON.parse(data);
        this.regenerateDropdown();
        this.admin.modal.ok('Done!', 'Definitions updated!');
    }

    /*
     * Modify selected definition.
     * Receives a definition label
     */
    save(label) {
        const obj = {
            _id:     label,
            type:    this.type.dropdown('get value'),
            enable:  this.enable.checkbox('is checked'),
            content: this.editor.getValue()
        }

        if (!obj._id) {
            this.admin.modal.error('Can\'t save!', 'Definition label is empty!');
            return;
        }

        if (!obj.type) {
            this.admin.modal.error('Can\'t save!', 'Definition type is not selected!');
            return;
        }

        if (!obj.content) {
            this.admin.modal.error('Can\'t save!', 'Definition YAML content is missing!');
            return;
        }

        this.admin.websocket.send('definition-save', JSON.stringify(obj));
    }

    /*
     * Delete selected definition.
     */
    delete() {
        const label = this.definitions.dropdown('get value');

        if (!label) {
            this.admin.modal.error('Can\'t delete!', 'Loaded definition label is empty!');
            return;
        }

        this.label.value = '';
        this.type.dropdown('clear');
        this.enable.checkbox('set unchecked');
        this.editor.setValue('');

        this.admin.websocket.send('definition-delete', label);
    }

    /*
     * Regenerate dropdown groups & options
     */
    regenerateDropdown() {
        // Cache selected value to restore later
        const label = this.definitions.dropdown('get value');

        // Clear existing options
        this.definitions.dropdown('clear');

        this.definitions.find('.menu .item')
            .not('#sources-definitions, #processors-definitions, #outputs-definitions')
            .remove();

        this.definitions.dropdown('refresh');

        // Build new options
        const types = {
            sources:    document.getElementById('sources-definitions'),
            processors: document.getElementById('processors-definitions'),
            //outputs:    document.getElementById('outputs-definitions')
        }

        for (const type in types) {
            const entries = DEFINITIONS[type];

            if (entries && entries.length > 0) types[type].style.display = 'block';
            else types[type].style.display = 'none';

            for (const entry of entries) {
                const option = '<div class="item" data-value="'+entry+'">'+entry+'</div>';
                types[type].insertAdjacentHTML('afterend', option);
            }
        }

        this.definitions.dropdown('refresh');

        // Restore selected value
        this.definitions.dropdown('set exactly', label);
    }
}
