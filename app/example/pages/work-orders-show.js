export default function (runtime) {
  const { useEffect } = runtime.React
  const { useNavigation } = runtime.lumi

  return function WorkOrderDetailLink({ params }) {
    const { go } = useNavigation()
    useEffect(() => {
      go({ to: '/example/work-orders', query: { drawer: 'example.work_order.show', record: params.id }, replace: true })
    }, [go, params.id])
    return null
  }
}
