package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Request body for recording an unsubscribe
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateUnsubscribeInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateUnsubscribeInput} and sets the default values.
     */
    public CreateUnsubscribeInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setChannel(ConsentChannel.forValue("email"));
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateUnsubscribeInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateUnsubscribeInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateUnsubscribeInput();
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the channel property value. The Channel the destination opted out on; `email` when omitted
     * @return a {@link ConsentChannel}
     */
    @jakarta.annotation.Nullable
    public ConsentChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the destination property value. What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ConsentChannel::forValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(SendingSourceInput::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the sendingSource property value. The sending source to opt out of: `broadcasts`, an Automation or a Topic of the Workspace, archived or not, or `everything` (leave entirely). On a Topic, `sendingSource` is `{ &quot;kind&quot;: &quot;topic&quot;, &quot;topicId&quot;: &quot;&quot; }`. Required on `email`, with no default: a request without it is refused with a validation problem naming `sendingSource`, since `broadcasts` is too little for a person who left all marketing and `everything` too much for one who left a newsletter. Optional on `telegram` and `sms`, where only `everything` (the default) is accepted: a person stops all of the Workspace&apos;s messages on the Channel
     * @return a {@link SendingSourceInput}
     */
    @jakarta.annotation.Nullable
    public SendingSourceInput getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the channel property value. The Channel the destination opted out on; `email` when omitted
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ConsentChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the destination property value. What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the sendingSource property value. The sending source to opt out of: `broadcasts`, an Automation or a Topic of the Workspace, archived or not, or `everything` (leave entirely). On a Topic, `sendingSource` is `{ &quot;kind&quot;: &quot;topic&quot;, &quot;topicId&quot;: &quot;&quot; }`. Required on `email`, with no default: a request without it is refused with a validation problem naming `sendingSource`, since `broadcasts` is too little for a person who left all marketing and `everything` too much for one who left a newsletter. Optional on `telegram` and `sms`, where only `everything` (the default) is accepted: a person stops all of the Workspace&apos;s messages on the Channel
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSourceInput value) {
        this.backingStore.set("sendingSource", value);
    }
}
