// ErrorBoundary (TASK-093): необработанная ошибка рендера → страница 500 (§6.9),
// вместо белого экрана. Логирует ошибку, сбрасывается при смене маршрута.
import { Component, type ErrorInfo, type ReactNode } from 'react'
import { ServerErrorPage } from '../pages/ServerErrorPage'

interface Props {
  children: ReactNode
  resetKey?: string
}

interface State {
  hasError: boolean
}

export class AppErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false }

  static getDerivedStateFromError(): State {
    return { hasError: true }
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    // eslint-disable-next-line no-console
    console.error('render error:', error, info.componentStack)
  }

  componentDidUpdate(prevProps: Props): void {
    // Смена маршрута (resetKey) позволяет пользователю «выйти» из ошибки.
    if (this.state.hasError && prevProps.resetKey !== this.props.resetKey) {
      this.setState({ hasError: false })
    }
  }

  render(): ReactNode {
    if (this.state.hasError) {
      return <ServerErrorPage />
    }
    return this.props.children
  }
}