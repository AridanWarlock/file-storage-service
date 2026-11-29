export function errorMessage(error: unknown) {
  if (error instanceof Error && !(error instanceof TypeError)) {
    return error.message
  }
  return 'Связь с сервером потеряна. Попробуйте ещё раз.'
}
