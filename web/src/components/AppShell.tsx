import {
  ArchiveIcon,
  ChevronDownIcon,
  CubeIcon,
  DashboardIcon,
  ExitIcon,
  HamburgerMenuIcon,
  LayersIcon,
  PersonIcon,
} from '@radix-ui/react-icons'
import {
  Avatar,
  Box,
  Button,
  DropdownMenu,
  Flex,
  IconButton,
  Separator,
  Text,
} from '@radix-ui/themes'
import { useEffect, useState } from 'react'
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'
import { initials } from '../utils/format'

const navigation = [
  { to: '/', label: 'Overview', icon: DashboardIcon, end: true },
  { to: '/products', label: 'Products', icon: CubeIcon },
  { to: '/product-families', label: 'Product families', icon: LayersIcon },
  { to: '/orders', label: 'Orders', icon: ArchiveIcon },
  { to: '/team', label: 'Team', icon: PersonIcon },
]

export function AppShell() {
  const { user, signOut } = useAuth()
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const location = useLocation()
  const navigate = useNavigate()

  useEffect(() => {
    setSidebarOpen(false)
  }, [location.pathname])

  if (!user) return null

  return (
    <div className="app-shell">
      <header className="app-header">
        <Flex align="center" gap="3">
          <IconButton
            className="menu-toggle"
            variant="ghost"
            color="gray"
            aria-label="Open navigation"
            onClick={() => setSidebarOpen((open) => !open)}
          >
            <HamburgerMenuIcon />
          </IconButton>
          <div className="brand-mark" aria-hidden="true">
            A
          </div>
          <div>
            <Text as="div" weight="bold" size="4" className="brand-name">
              ACME-ERP
            </Text>
            <Text as="div" size="1" color="gray" className="brand-subtitle">
              Enterprise resource planning
            </Text>
          </div>
        </Flex>

        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            <Button variant="ghost" color="gray" className="account-trigger">
              <Avatar
                size="2"
                radius="full"
                color="orange"
                fallback={initials(user.name)}
              />
              <Box className="account-copy">
                <Text as="div" size="2" weight="medium">
                  {user.name}
                </Text>
                <Text as="div" size="1" color="gray">
                  {user.email}
                </Text>
              </Box>
              <ChevronDownIcon />
            </Button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Content align="end" style={{ minWidth: 220 }}>
            <DropdownMenu.Label>{user.role === 'admin' ? 'Administrator' : 'Staff'}</DropdownMenu.Label>
            <DropdownMenu.Item onSelect={() => navigate('/team')}>
              <PersonIcon /> Team
            </DropdownMenu.Item>
            <DropdownMenu.Separator />
            <DropdownMenu.Item
              color="red"
              onSelect={() => {
                signOut()
                navigate('/login')
              }}
            >
              <ExitIcon /> Sign out
            </DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      </header>

      <aside className={`app-sidebar${sidebarOpen ? ' app-sidebar--open' : ''}`}>
        <nav aria-label="Primary navigation">
          <Text as="p" size="1" weight="medium" color="gray" className="nav-heading">
            Workspace
          </Text>
          {navigation.map((item) => {
            const Icon = item.icon
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  `nav-link${isActive ? ' nav-link--active' : ''}`
                }
              >
                <Icon />
                <span>{item.label}</span>
              </NavLink>
            )
          })}
        </nav>
        <div className="sidebar-footer">
          <Separator size="4" />
          <Text as="p" size="1" color="gray">
            ACME, Inc · ERP v1
          </Text>
        </div>
      </aside>

      {sidebarOpen ? (
        <button
          type="button"
          className="sidebar-scrim"
          aria-label="Close navigation"
          onClick={() => setSidebarOpen(false)}
        />
      ) : null}

      <main className="app-main">
        <Outlet />
      </main>
    </div>
  )
}
