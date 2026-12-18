package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The message and sending verdict a send Step would have.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PathPreviewSend implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PathPreviewSend} and sets the default values.
     */
    public PathPreviewSend() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PathPreviewSend}
     */
    @jakarta.annotation.Nonnull
    public static PathPreviewSend createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PathPreviewSend();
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
     * Gets the buttons property value. The buttons property
     * @return a {@link java.util.List<PreviewMessageButton>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<PreviewMessageButton> getButtons() {
        return this.backingStore.get("buttons");
    }
    /**
     * Gets the deferralCause property value. Why the send would wait until `deferredUntil`.
     * @return a {@link DeferralCause}
     */
    @jakarta.annotation.Nullable
    public DeferralCause getDeferralCause() {
        return this.backingStore.get("deferralCause");
    }
    /**
     * Gets the deferredUntil property value. The deferredUntil property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getDeferredUntil() {
        return this.backingStore.get("deferredUntil");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("buttons", (n) -> { this.setButtons(n.getCollectionOfObjectValues(PreviewMessageButton::createFromDiscriminatorValue)); });
        deserializerMap.put("deferralCause", (n) -> { this.setDeferralCause(n.getEnumValue(DeferralCause::forValue)); });
        deserializerMap.put("deferredUntil", (n) -> { this.setDeferredUntil(n.getOffsetDateTimeValue()); });
        deserializerMap.put("holdReason", (n) -> { this.setHoldReason(n.getEnumValue(HoldReason::forValue)); });
        deserializerMap.put("html", (n) -> { this.setHtml(n.getStringValue()); });
        deserializerMap.put("imageUrl", (n) -> { this.setImageUrl(n.getStringValue()); });
        deserializerMap.put("renderError", (n) -> { this.setRenderError(n.getStringValue()); });
        deserializerMap.put("skippedReason", (n) -> { this.setSkippedReason(n.getEnumValue(SkippedReason::forValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getStringValue()); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        deserializerMap.put("verdict", (n) -> { this.setVerdict(n.getEnumValue(PreviewSendVerdict::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the holdReason property value. Why the send would be held: its Sending setup is not ready.
     * @return a {@link HoldReason}
     */
    @jakarta.annotation.Nullable
    public HoldReason getHoldReason() {
        return this.backingStore.get("holdReason");
    }
    /**
     * Gets the html property value. The html property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHtml() {
        return this.backingStore.get("html");
    }
    /**
     * Gets the imageUrl property value. The imageUrl property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getImageUrl() {
        return this.backingStore.get("imageUrl");
    }
    /**
     * Gets the renderError property value. Why the message cannot be rendered for the Contact, in the renderer&apos;s words.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRenderError() {
        return this.backingStore.get("renderError");
    }
    /**
     * Gets the skippedReason property value. Why the send would be skipped for its recipients.
     * @return a {@link SkippedReason}
     */
    @jakarta.annotation.Nullable
    public SkippedReason getSkippedReason() {
        return this.backingStore.get("skippedReason");
    }
    /**
     * Gets the subject property value. The subject property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSubject() {
        return this.backingStore.get("subject");
    }
    /**
     * Gets the text property value. The text property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the verdict property value. The verdict property
     * @return a {@link PreviewSendVerdict}
     */
    @jakarta.annotation.Nullable
    public PreviewSendVerdict getVerdict() {
        return this.backingStore.get("verdict");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("buttons", this.getButtons());
        writer.writeEnumValue("deferralCause", this.getDeferralCause());
        writer.writeOffsetDateTimeValue("deferredUntil", this.getDeferredUntil());
        writer.writeEnumValue("holdReason", this.getHoldReason());
        writer.writeStringValue("html", this.getHtml());
        writer.writeStringValue("imageUrl", this.getImageUrl());
        writer.writeStringValue("renderError", this.getRenderError());
        writer.writeEnumValue("skippedReason", this.getSkippedReason());
        writer.writeStringValue("subject", this.getSubject());
        writer.writeStringValue("text", this.getText());
        writer.writeEnumValue("verdict", this.getVerdict());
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
     * Sets the buttons property value. The buttons property
     * @param value Value to set for the buttons property.
     */
    public void setButtons(@jakarta.annotation.Nullable final java.util.List<PreviewMessageButton> value) {
        this.backingStore.set("buttons", value);
    }
    /**
     * Sets the deferralCause property value. Why the send would wait until `deferredUntil`.
     * @param value Value to set for the deferralCause property.
     */
    public void setDeferralCause(@jakarta.annotation.Nullable final DeferralCause value) {
        this.backingStore.set("deferralCause", value);
    }
    /**
     * Sets the deferredUntil property value. The deferredUntil property
     * @param value Value to set for the deferredUntil property.
     */
    public void setDeferredUntil(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("deferredUntil", value);
    }
    /**
     * Sets the holdReason property value. Why the send would be held: its Sending setup is not ready.
     * @param value Value to set for the holdReason property.
     */
    public void setHoldReason(@jakarta.annotation.Nullable final HoldReason value) {
        this.backingStore.set("holdReason", value);
    }
    /**
     * Sets the html property value. The html property
     * @param value Value to set for the html property.
     */
    public void setHtml(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("html", value);
    }
    /**
     * Sets the imageUrl property value. The imageUrl property
     * @param value Value to set for the imageUrl property.
     */
    public void setImageUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("imageUrl", value);
    }
    /**
     * Sets the renderError property value. Why the message cannot be rendered for the Contact, in the renderer&apos;s words.
     * @param value Value to set for the renderError property.
     */
    public void setRenderError(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("renderError", value);
    }
    /**
     * Sets the skippedReason property value. Why the send would be skipped for its recipients.
     * @param value Value to set for the skippedReason property.
     */
    public void setSkippedReason(@jakarta.annotation.Nullable final SkippedReason value) {
        this.backingStore.set("skippedReason", value);
    }
    /**
     * Sets the subject property value. The subject property
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subject", value);
    }
    /**
     * Sets the text property value. The text property
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the verdict property value. The verdict property
     * @param value Value to set for the verdict property.
     */
    public void setVerdict(@jakarta.annotation.Nullable final PreviewSendVerdict value) {
        this.backingStore.set("verdict", value);
    }
}
