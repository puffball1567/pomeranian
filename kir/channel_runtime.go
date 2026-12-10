package kir

// Queue storage is allocated once; copied data messages do not allocate. The state
// cannot contain a channel/owner, so handle copies cannot create owner cycles.
const cppChannelPrelude = `
#include <memory>
#include <vector>
#include <mutex>
#include <condition_variable>
#include <new>
#include <stdexcept>
#include <system_error>
template<class T> struct kir_channel_state {
  explicit kir_channel_state(std::size_t capacity): values(capacity) {}
  std::vector<T> values;
  std::size_t head=0, count=0;
  bool closed=false;
  std::mutex mutex;
  std::condition_variable readable, writable;
};
template<class T> static std::shared_ptr<kir_channel_state<T>> kir_channel_new(std::int64_t capacity) noexcept {
  if(capacity<=0 || capacity>65536) return {};
  try { return std::make_shared<kir_channel_state<T>>(static_cast<std::size_t>(capacity)); }
  catch(const std::bad_alloc&) { return {}; }
  catch(const std::system_error&) { return {}; }
}
// @borrows(channel)
template<class T> static bool kir_channel_send(const std::shared_ptr<kir_channel_state<T>>& channel, T value) noexcept {
  if(!channel) return false;
  try {
    std::unique_lock<std::mutex> lock(channel->mutex);
    channel->writable.wait(lock,[&]{return channel->closed || channel->count<channel->values.size();});
    if(channel->closed) return false;
    auto& values=channel->values;
    const auto capacity=values.size();
    if(capacity==0) return false;
    const auto index=(channel->head+channel->count)%capacity;
    values.at(index)=value;
    ++channel->count;
    lock.unlock(); channel->readable.notify_one(); return true;
  } catch(const std::out_of_range&) { return false; }
  catch(const std::system_error&) { return false; }
}
// @borrows(channel)
template<class Result,class T> static Result kir_channel_receive(const std::shared_ptr<kir_channel_state<T>>& channel) noexcept {
  if(!channel) return {false,T{}};
  try {
    std::unique_lock<std::mutex> lock(channel->mutex);
    channel->readable.wait(lock,[&]{return channel->closed || channel->count!=0;});
    if(channel->count==0) return {false,T{}};
    const auto& values=channel->values;
    const auto index=channel->head;
    const T value=values.at(index);
    channel->head=(index+1)%values.size(); --channel->count;
    lock.unlock(); channel->writable.notify_one(); return {true,value};
  } catch(const std::out_of_range&) { return {false,T{}}; }
  catch(const std::system_error&) { return {false,T{}}; }
}
// @borrows(channel)
template<class T> static bool kir_channel_close(const std::shared_ptr<kir_channel_state<T>>& channel) noexcept {
  if(!channel) return false;
  try {
    std::unique_lock<std::mutex> lock(channel->mutex);
    if(channel->closed) return false;
    channel->closed=true;
    lock.unlock(); channel->readable.notify_all(); channel->writable.notify_all(); return true;
  } catch(const std::system_error&) { return false; }
}

`
