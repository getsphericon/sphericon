package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * What the Test send of an email broadcast did
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TestSendEmailBroadcastResult implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TestSendEmailBroadcastResult} and sets the default values.
     */
    public TestSendEmailBroadcastResult() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TestSendEmailBroadcastResult}
     */
    @jakarta.annotation.Nonnull
    public static TestSendEmailBroadcastResult createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TestSendEmailBroadcastResult();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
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
     * Gets the captured property value. true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):the preview was captured there, not sent to the address named.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("sender", (n) -> { this.setSender(n.getEnumValue(TestSendSender::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. The From address of the preview: the Workspace&apos;s own on a verified Sending domain, or else theSystem sender, which is not the address Contacts will see (ADR 0041). It is the Systemsender&apos;s address exactly when `sender` is `system`.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the sender property value. The sender that made the Test send: the System sender, or the Integration the broadcast sends through (ADR 0256)
     * @return a {@link TestSendSender}
     */
    @jakarta.annotation.Nullable
    public TestSendSender getSender() {
        return this.backingStore.get("sender");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("captured", this.getCaptured());
        writer.writeStringValue("from", this.getFrom());
        writer.writeEnumValue("sender", this.getSender());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the captured property value. true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):the preview was captured there, not sent to the address named.
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the from property value. The From address of the preview: the Workspace&apos;s own on a verified Sending domain, or else theSystem sender, which is not the address Contacts will see (ADR 0041). It is the Systemsender&apos;s address exactly when `sender` is `system`.
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the sender property value. The sender that made the Test send: the System sender, or the Integration the broadcast sends through (ADR 0256)
     * @param value Value to set for the sender property.
     */
    public void setSender(@jakarta.annotation.Nullable final TestSendSender value) {
        this.backingStore.set("sender", value);
    }
}
