import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { ApiError, useApi } from '../api'

const ownImagesKey = ['own-images']

export function useOwnImages() {
  const api = useApi()
  return useQuery({ queryKey: ownImagesKey, queryFn: () => api.ownImages() })
}

// It is done once the list is without the image. The list is read again also after a
// failure, because the message can be gone although the server says that it failed.
export function useDeleteOwnImage(onDeleted: () => void) {
  const api = useApi()
  const queries = useQueryClient()
  const readAgain = () => queries.invalidateQueries({ queryKey: ownImagesKey })
  return useMutation({
    mutationFn: async (imageId: string) => {
      try {
        await api.deleteOwnImage(imageId)
      } catch (error) {
        // Someone who deletes it in two tabs has what they want.
        if (!(error instanceof ApiError && error.status === 404)) throw error
      }
    },
    onSuccess: async () => {
      await readAgain()
      onDeleted()
    },
    onError: readAgain,
  })
}
