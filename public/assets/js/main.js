function resizeIframe(obj) {
    if (obj && obj.contentWindow && obj.contentWindow.document) {
        obj.style.height = obj.contentWindow.document.body.scrollHeight + 'px';
    }
}

$(document).ready(function () {
    $('a.getcontent').on('click', function (e) {
        e.preventDefault(); // avoid following the link

        var link = $(this);
        console.log('a clicked');

        var popupInstance = $('button').popup({
            afterOpen: function () {
                console.log(link.data('action'));

                if (link.data('action') === 'getimage') {
                    $('.popup__title').html('');
                    $('.popup__body').html(
                        '<img src="' + link.data('alias') + '" alt="' + link.data('alias') + '">'
                    );

                } else if (link.data('action') === 'gettext') {
                    $('.popup__title').html(
                        '<strong><a target="_blank" href="' + link.data('alias') + '">' +
                        '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" ' +
                        'viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" ' +
                        'stroke-linecap="round" stroke-linejoin="round" class="feather feather-link-2">' +
                        '<path d="M15 7h3a5 5 0 0 1 5 5 5 5 0 0 1-5 5h-3m-6 0H6a5 5 0 0 1-5-5 ' +
                        '5 5 0 0 1 5-5h3"></path>' +
                        '<line x1="8" y1="12" x2="16" y2="12"></line></svg>' +
                        link.data('alias') + '</a></strong>'
                    );

                    $('.popup__body').html(
                        '<iframe id="myiFrame" frameborder="0" class="pre" scrolling="no" ' +
                        'onload="resizeIframe(this)" sandbox="allow-same-origin" ' +
                        'src="' + link.data('alias') + '"></iframe>'
                    );

                    $("#myiFrame").on("load", function () {
                        let head = $("#myiFrame").contents().find("head");
                        let font = '<link href="https://fonts.googleapis.com/css2?family=Fira+Mono&display=swap" rel="stylesheet">';
                        let css = '<style>pre {font-family: "Fira Mono", monospace !important; font-size: 12px; word-wrap: break-word!important; white-space: pre-wrap !important;}</style>';
                        $(head).append(font);
                        $(head).append(css);
                    });

                } else if (link.data('action') === 'getiframe') {
                    $('.popup__title').html(
                        '<strong><a target="_blank" href="' + link.data('alias') + '">' +
                        '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" ' +
                        'viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" ' +
                        'stroke-linecap="round" stroke-linejoin="round" class="feather feather-link-2">' +
                        '<path d="M15 7h3a5 5 0 0 1 5 5 5 5 0 0 1-5 5h-3m-6 0H6a5 5 0 0 1-5-5 ' +
                        '5 5 0 0 1 5-5h3"></path>' +
                        '<line x1="8" y1="12" x2="16" y2="12"></line></svg>' +
                        link.data('alias') + '</a></strong>'
                    );

                    $('.popup__body').html(
                        '<iframe frameborder="0" scrolling="no" onload="resizeIframe(this)" ' +
                        'sandbox="allow-same-origin allow-scripts allow-popups allow-forms" ' +
                        'src="' + link.data('alias') + '"></iframe>'
                    );

                } else {
                    $('.popup__title').html('');
                }
            }
        });

        popupInstance.open();
    });
});
