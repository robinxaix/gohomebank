import { Card, Button, Switch, Select, Input } from '@mantine/core';
import { IconUser, IconBell, IconPalette, IconShield, IconDatabase, IconGlobe, IconMoon, IconSun } from '@tabler/icons-react';
import { useState } from 'react';

function SettingsPanel() {
  const [notifications, setNotifications] = useState(true);
  const [darkMode, setDarkMode] = useState(true);
  const [language, setLanguage] = useState<string | null>('en');
  const [currency, setCurrency] = useState<string | null>('USD');

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Settings</h2>
          <p className="text-gray-400">Configure your preferences</p>
        </div>
        <Button>Save Changes</Button>
      </div>

      <Card bg="dark.7" p="lg">
        <h3 className="font-semibold mb-6 flex items-center gap-2">
          <IconUser className="w-5 h-5" />
          Profile
        </h3>
        <div className="space-y-4">
          <div>
            <label className="text-sm font-medium text-gray-400 mb-1 block">Name</label>
            <Input defaultValue="John Doe" />
          </div>
          <div>
            <label className="text-sm font-medium text-gray-400 mb-1 block">Email</label>
            <Input type="email" defaultValue="john@example.com" />
          </div>
          <div>
            <label className="text-sm font-medium text-gray-400 mb-1 block">Password</label>
            <Input type="password" placeholder="Enter new password" />
          </div>
        </div>
      </Card>

      <Card bg="dark.7" p="lg">
        <h3 className="font-semibold mb-6 flex items-center gap-2">
          <IconPalette className="w-5 h-5" />
          Appearance
        </h3>
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              {darkMode ? <IconMoon className="w-5 h-5" /> : <IconSun className="w-5 h-5" />}
              <span>Dark Mode</span>
            </div>
            <Switch checked={darkMode} onChange={(e) => setDarkMode(e.target.checked)} />
          </div>
          <div>
            <label className="text-sm font-medium text-gray-400 mb-1 block">Theme Color</label>
            <Select
              value="indigo"
              data={[
                { value: 'indigo', label: 'Indigo' },
                { value: 'purple', label: 'Purple' },
                { value: 'blue', label: 'Blue' },
                { value: 'green', label: 'Green' },
              ]}
            />
          </div>
        </div>
      </Card>

      <Card bg="dark.7" p="lg">
        <h3 className="font-semibold mb-6 flex items-center gap-2">
          <IconBell className="w-5 h-5" />
          Notifications
        </h3>
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <span>Email Notifications</span>
            <Switch checked={notifications} onChange={(e) => setNotifications(e.target.checked)} />
          </div>
          <div className="flex items-center justify-between">
            <span>Budget Alerts</span>
            <Switch checked={true} />
          </div>
          <div className="flex items-center justify-between">
            <span>Transaction Reminders</span>
            <Switch checked={false} />
          </div>
        </div>
      </Card>

      <Card bg="dark.7" p="lg">
        <h3 className="font-semibold mb-6 flex items-center gap-2">
          <IconGlobe className="w-5 h-5" />
          Language & Region
        </h3>
        <div className="space-y-4">
          <div>
            <label className="text-sm font-medium text-gray-400 mb-1 block">Language</label>
            <Select
              value={language}
              onChange={(value) => setLanguage(value)}
              data={[
                { value: 'en', label: 'English' },
                { value: 'zh', label: '中文' },
                { value: 'fr', label: 'Français' },
                { value: 'de', label: 'Deutsch' },
              ]}
            />
          </div>
          <div>
            <label className="text-sm font-medium text-gray-400 mb-1 block">Currency</label>
            <Select
              value={currency}
              onChange={(value) => setCurrency(value)}
              data={[
                { value: 'USD', label: 'US Dollar ($)' },
                { value: 'EUR', label: 'Euro (€)' },
                { value: 'CNY', label: 'Chinese Yuan (¥)' },
                { value: 'GBP', label: 'British Pound (£)' },
              ]}
            />
          </div>
        </div>
      </Card>

      <Card bg="dark.7" p="lg">
        <h3 className="font-semibold mb-6 flex items-center gap-2">
          <IconDatabase className="w-5 h-5" />
          Data & Storage
        </h3>
        <div className="space-y-4">
          <Button variant="outline" fullWidth>Export Data</Button>
          <Button variant="outline" fullWidth>Import Data</Button>
          <Button variant="outline" color="red" fullWidth>Reset Data</Button>
        </div>
      </Card>

      <Card bg="dark.7" p="lg">
        <h3 className="font-semibold mb-6 flex items-center gap-2">
          <IconShield className="w-5 h-5" />
          Security
        </h3>
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <span>Two-Factor Authentication</span>
            <Switch checked={false} />
          </div>
          <div className="flex items-center justify-between">
            <span>Auto-lock after 5 minutes</span>
            <Switch checked={true} />
          </div>
        </div>
      </Card>
    </div>
  );
}

export default SettingsPanel;