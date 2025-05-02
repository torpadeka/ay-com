interface Window {
    google: {
        accounts: {
            oauth2: {
                initCodeClient(options: {
                    client_id: string;
                    scope: string;
                    redirect_uri: string;
                    ux_mode: string;
                    callback: (response: any) => void;
                }): any;
            };
        };
    };
}