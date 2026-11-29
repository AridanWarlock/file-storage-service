export function errorMessage(error: unknown) {
  if (error instanceof TypeError || !(error instanceof Error)) {
    return 'Связь с сервером потеряна. Попробуйте ещё раз.'
  }
  return error.message
}
