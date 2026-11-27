/*
 * Admin webpage core.
 *
 * Allows to set global graph settings and
 * manage registered users
 */
window.addEventListener('DOMContentLoaded', function() {

    class Admin {
        constructor() {
            // Prepare modal window first
            this.modal = new Modal();

            // Web GUI notifications
            this.notifications = new Notifications(this);

            // Websocket connection for the client-server-client communication
            this.websocket = new Websocket(this);

            // Global graph settings
            this.settings = new Settings(this);

            // Data connections definitions
            this.definitions = new Definitions(this);

            // Query formatting
            this.formats = new Formats(this);

            // Graph nodes styling groups
            this.groups = new Groups(this);

            // Registered users management
            this.users = new Users(this);

            // Administrators only actions
            this.actions = new AdminActions(this);
        }
    }

    const admin = new Admin();

});
