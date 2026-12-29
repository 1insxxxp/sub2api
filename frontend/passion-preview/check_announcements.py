"""Verify the admin announcements list with synthetic API fixtures."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api as mock_admin_api


ANNOUNCEMENTS = [
    dict(id=101, title='系统维护通知', content='合成预览内容', status='active', notify_mode='popup',
         targeting={'any_of': []}, starts_at=None, ends_at=None, created_by=1, updated_by=1,
         created_at='2026-12-20T10:00:00Z', updated_at='2026-12-20T10:00:00Z'),
    dict(id=102, title='活动安排与服务说明', content='合成公告内容', status='draft', notify_mode='silent',
         targeting={'any_of': [{'all_of': []}]}, starts_at='2026-12-21T10:00:00Z', ends_at=None,
         created_by=1, updated_by=1, created_at='2026-12-19T10:00:00Z', updated_at='2026-12-19T10:00:00Z'),
    dict(id=103, title='Announcement with a long title for narrow viewport wrapping checks',
         content='Synthetic fixture body', status='archived', notify_mode='popup',
         targeting={'any_of': []}, starts_at=None, ends_at='2026-12-22T10:00:00Z',
         created_by=1, updated_by=1, created_at='2026-12-18T10:00:00Z', updated_at='2026-12-18T10:00:00Z'),
]

READ_STATUS = [
    dict(user_id=1, email='fixture-one@example.test', username='Fixture User', balance=12.34,
         eligible=True, read_at='2026-12-21T10:00:00Z'),
    dict(user_id=2, email='fixture-two@example.test', username='Fixture User Two', balance=0,
         eligible=False, read_at=None),
]


def mock_api(route, port, requests, writes):
    url = urlsplit(route.request.url)
    if url.hostname != '127.0.0.1' or url.port != port:
        return route.abort()
    if not url.path.startswith('/api/'):
        return route.continue_()

    path = url.path.removeprefix('/api/v1')
    if path == '/admin/announcements':
        if route.request.method != 'GET':
            writes.append(route.request.method)
            return route.fulfill(json=dict(code=0, data={}))
        query = parse_qs(url.query)
        requests.append((path, query))
        status = query.get('status', [''])[0]
        search = query.get('search', [''])[0].strip().lower()
        rows = [row for row in ANNOUNCEMENTS
                if (not status or row['status'] == status)
                and (not search or search in row['title'].lower())]
        sort_by = query.get('sort_by', ['created_at'])[0]
        sort_order = query.get('sort_order', ['desc'])[0]
        if sort_by in {'title', 'status', 'notify_mode', 'created_at'}:
            rows.sort(key=lambda row: row[sort_by], reverse=sort_order != 'asc')
        page = int(query.get('page', ['1'])[0])
        page_size = int(query.get('page_size', ['20'])[0])
        total = len(rows)
        pages = (total + page_size - 1) // page_size
        start = (page - 1) * page_size
        items = rows[start:start + page_size]
        if not search and not status:
            total = 25
            pages = 2
            if page == 1:
                items = ANNOUNCEMENTS
            else:
                items = [ANNOUNCEMENTS[-1]]
        return route.fulfill(json=dict(code=0, data=dict(
            items=items, total=total, page=page, page_size=page_size, pages=pages)))

    if path == '/admin/groups/all':
        return route.fulfill(json=dict(code=0, data=[]))

    parts = path.strip('/').split('/')
    if len(parts) == 4 and parts[:2] == ['admin', 'announcements'] and parts[3] == 'read-status':
        if route.request.method != 'GET':
            writes.append(route.request.method)
            return route.fulfill(json=dict(code=0, data={}))
        requests.append((path, parse_qs(url.query)))
        query = parse_qs(url.query)
        search = query.get('search', [''])[0].lower()
        items = [row for row in READ_STATUS if search in row['email'].lower()]
        return route.fulfill(json=dict(code=0, data=dict(
            items=items, total=len(items), page=int(query.get('page', ['1'])[0]),
            page_size=int(query.get('page_size', ['20'])[0]), pages=1)))

    return mock_admin_api(route, port)


def check_page(browser, args, width, mode):
    requests = []
    writes = []
    context = browser.new_context(
        viewport={'width': width, 'height': 960}, has_touch=width < 1024,
        locale='zh-CN', reduced_motion='reduce', service_workers='block')
    context.route('**/*', lambda route: mock_api(route, args.port, requests, writes))
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('table-page-size', '10');
        localStorage.setItem('table-page-size-source', 'user');
        localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(6000)
    page.goto(f'http://127.0.0.1:{args.port}/admin/announcements')

    workspace = page.locator('.announcements-workbench')
    expect(workspace).to_be_visible(timeout=15000)
    expect(page.locator('html')).to_have_attribute('data-theme', mode)
    table = workspace.locator('.p-data-table')
    expect(table).to_be_visible()
    rows = table.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3)
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), f'Page overflow at {width}'
    assert table.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), f'Table overflow at {width}'

    toolbar = workspace.locator('.admin-list-toolbar')
    search = toolbar.get_by_placeholder('搜索公告...')
    search.fill('维护')
    search.press('Enter')
    expect(rows).to_have_count(1)
    assert any(path == '/admin/announcements' and query.get('search') == ['维护']
               for path, query in requests)
    toolbar.locator('.p-query-clear').click()
    expect(search).to_be_focused()
    expect(search).to_have_value('')
    expect(rows).to_have_count(3)

    if width < 1024:
        filter_toggle = toolbar.locator('[data-test="admin-filter-toggle"]')
        expect(filter_toggle).to_have_attribute('aria-expanded', 'false')
        filter_toggle.click()
        expect(filter_toggle).to_have_attribute('aria-expanded', 'true')

    status = toolbar.locator('.p-select-trigger').first
    status.click()
    page.get_by_role('option', name='展示中', exact=True).click()
    expect(rows).to_have_count(1)
    assert any(path == '/admin/announcements' and query.get('status') == ['active']
               for path, query in requests)
    toolbar.get_by_role('button', name='刷新', exact=True).click()
    expect(rows).to_have_count(1)
    status.click()
    page.get_by_role('option', name='全部状态', exact=True).click()
    expect(rows).to_have_count(3)

    if width >= 1024:
        title_heading = table.get_by_role('button', name='标题', exact=True)
        title_heading.click()
        assert any(path == '/admin/announcements' and query.get('sort_by') == ['title']
                   and query.get('sort_order') == ['asc'] for path, query in requests)

    page.locator('.p-pagination').get_by_role('button', name='下一页', exact=True).click()
    expect(rows).to_have_count(1)
    assert any(path == '/admin/announcements' and query.get('page') == ['2']
               for path, query in requests)
    page.locator('.p-pagination').get_by_role('button', name='上一页', exact=True).click()
    expect(rows).to_have_count(3)

    if width < 1024:
        target_row = table.locator('[data-mobile-table-row]').filter(has_text='#101')
    else:
        target_row = table.locator('tbody tr[data-row-id="101"]')
    expect(target_row).to_have_count(1)

    if width < 1024:
        action_buttons = target_row.locator('.admin-record-actions button')
        undersized = action_buttons.evaluate_all('''nodes => nodes.map(node => {
          const box = node.getBoundingClientRect();
          return {title: node.title, width: Math.round(box.width), height: Math.round(box.height)};
        }).filter(item => item.width < 44 || item.height < 44)''')
        assert not undersized, f'Announcement action touch targets at {width}: {undersized}'

    delete_button = target_row.locator('button[title="删除"]')
    delete_button.click()
    confirmation = page.get_by_role('dialog', name='删除公告', exact=True)
    expect(confirmation).to_be_visible()
    expect(confirmation).to_contain_text('确定要删除该公告吗？此操作无法撤销。')
    description_id = confirmation.get_attribute('aria-describedby')
    assert description_id and confirmation.locator(f'#{description_id}').inner_text() == '确定要删除该公告吗？此操作无法撤销。'
    assert confirmation.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), f'Confirmation overflow at {width}'
    if width < 1024:
        assert confirmation.locator('.p-confirm-actions button').evaluate_all(
            'els => els.every(el => el.offsetWidth >= 44 && el.offsetHeight >= 44)'), f'Confirmation touch targets at {width}'
    confirmation.get_by_role('button', name='取消', exact=True).click()
    expect(confirmation).to_have_count(0)
    expect(delete_button).to_be_focused()

    preview_button = target_row.locator('button[title="预览"]')
    preview_button.click()
    preview = page.locator('.announcement-popup-dialog[open]')
    expect(preview).to_be_visible()
    expect(preview).to_contain_text('系统维护通知')
    assert preview.evaluate('el => el.scrollWidth <= innerWidth'), f'Preview overflow at {width}'
    assert preview.get_attribute('data-side') == 'right', f'Preview is not a right drawer at {width}'
    geometry = preview.evaluate('''el => {
      const rect = el.getBoundingClientRect();
      return {left: Math.round(rect.left), right: Math.round(rect.right), width: Math.round(rect.width)};
    }''')
    assert geometry['right'] >= width - 1, f'Preview is not attached to the right edge at {width}: {geometry}'
    if width <= 639:
        assert geometry['left'] <= 1, f'Mobile announcement drawer is not full width at {width}: {geometry}'
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'announcements-preview-{width}-{mode}.png',
                        full_page=True, animations='disabled')
    page.get_by_test_id('announcement-popup-dismiss').click()
    expect(preview).to_have_count(0)

    read_button = target_row.locator('button[title="已读情况"]')
    read_button.click()
    dialog = page.get_by_role('dialog', name='已读情况', exact=True)
    expect(dialog).to_be_visible()
    expect(dialog).to_contain_text('fixture-one@example.test')
    assert any(path.endswith('/read-status') for path, _ in requests)
    query = dialog.get_by_role('searchbox')
    query.fill('fixture-two')
    query.press('Enter')
    expect(dialog).to_contain_text('fixture-two@example.test')
    expect(dialog).not_to_contain_text('fixture-one@example.test')
    dialog.locator('.p-query-clear').click()
    expect(query).to_be_focused()
    expect(dialog).to_contain_text('fixture-one@example.test')
    if width < 768:
        mobile_sort = dialog.locator('.announcement-read-mobile-sort')
        expect(mobile_sort).to_be_visible()
        mobile_sort.locator('[data-test="read-status-sort-by"]').click()
        page.get_by_role('option', name='用户名', exact=True).click()
        assert any(path.endswith('/read-status') and query.get('sort_by') == ['username']
                   and query.get('sort_order') == ['asc'] for path, query in requests)
        mobile_sort.locator('[data-test="read-status-sort-direction"]').click()
        assert any(path.endswith('/read-status') and query.get('sort_by') == ['username']
                   and query.get('sort_order') == ['desc'] for path, query in requests)
    if width < 768:
        assert dialog.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), f'Read dialog overflow at {width}'
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'announcements-read-status-{width}-{mode}.png',
                        full_page=True, animations='disabled')
    page.keyboard.press('Escape')
    expect(dialog).to_have_count(0)
    expect(read_button).to_be_focused()

    assert not writes, f'Unexpected mutating requests: {writes}'
    assert not errors, errors
    context.close()
    print(f'announcements {width} {mode} passed', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=args.chrome)
        for width in args.widths:
            for mode in args.themes:
                check_page(browser, args, width, mode)
        browser.close()


if __name__ == '__main__':
    main()
