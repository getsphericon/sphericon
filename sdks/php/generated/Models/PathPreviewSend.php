<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The message and sending verdict a send Step would have.
*/
class PathPreviewSend implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PathPreviewSend and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PathPreviewSend
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PathPreviewSend {
        return new PathPreviewSend();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the buttons property value. The buttons property
     * @return array<PreviewMessageButton>|null
    */
    public function getButtons(): ?array {
        $val = $this->getBackingStore()->get('buttons');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, PreviewMessageButton::class);
            /** @var array<PreviewMessageButton>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'buttons'");
    }

    /**
     * Gets the deferralCause property value. Why the send would wait until `deferredUntil`.
     * @return DeferralCause|null
    */
    public function getDeferralCause(): ?DeferralCause {
        $val = $this->getBackingStore()->get('deferralCause');
        if (is_null($val) || $val instanceof DeferralCause) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deferralCause'");
    }

    /**
     * Gets the deferredUntil property value. The deferredUntil property
     * @return DateTime|null
    */
    public function getDeferredUntil(): ?DateTime {
        $val = $this->getBackingStore()->get('deferredUntil');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deferredUntil'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'buttons' => fn(ParseNode $n) => $o->setButtons($n->getCollectionOfObjectValues([PreviewMessageButton::class, 'createFromDiscriminatorValue'])),
            'deferralCause' => fn(ParseNode $n) => $o->setDeferralCause($n->getEnumValue(DeferralCause::class)),
            'deferredUntil' => fn(ParseNode $n) => $o->setDeferredUntil($n->getDateTimeValue()),
            'holdReason' => fn(ParseNode $n) => $o->setHoldReason($n->getEnumValue(HoldReason::class)),
            'html' => fn(ParseNode $n) => $o->setHtml($n->getStringValue()),
            'imageUrl' => fn(ParseNode $n) => $o->setImageUrl($n->getStringValue()),
            'renderError' => fn(ParseNode $n) => $o->setRenderError($n->getStringValue()),
            'skippedReason' => fn(ParseNode $n) => $o->setSkippedReason($n->getEnumValue(SkippedReason::class)),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getStringValue()),
            'text' => fn(ParseNode $n) => $o->setText($n->getStringValue()),
            'verdict' => fn(ParseNode $n) => $o->setVerdict($n->getEnumValue(PreviewSendVerdict::class)),
        ];
    }

    /**
     * Gets the holdReason property value. Why the send would be held: its Sending setup is not ready.
     * @return HoldReason|null
    */
    public function getHoldReason(): ?HoldReason {
        $val = $this->getBackingStore()->get('holdReason');
        if (is_null($val) || $val instanceof HoldReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'holdReason'");
    }

    /**
     * Gets the html property value. The html property
     * @return string|null
    */
    public function getHtml(): ?string {
        $val = $this->getBackingStore()->get('html');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'html'");
    }

    /**
     * Gets the imageUrl property value. The imageUrl property
     * @return string|null
    */
    public function getImageUrl(): ?string {
        $val = $this->getBackingStore()->get('imageUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'imageUrl'");
    }

    /**
     * Gets the renderError property value. Why the message cannot be rendered for the Contact, in the renderer's words.
     * @return string|null
    */
    public function getRenderError(): ?string {
        $val = $this->getBackingStore()->get('renderError');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'renderError'");
    }

    /**
     * Gets the skippedReason property value. Why the send would be skipped for its recipients.
     * @return SkippedReason|null
    */
    public function getSkippedReason(): ?SkippedReason {
        $val = $this->getBackingStore()->get('skippedReason');
        if (is_null($val) || $val instanceof SkippedReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skippedReason'");
    }

    /**
     * Gets the subject property value. The subject property
     * @return string|null
    */
    public function getSubject(): ?string {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subject'");
    }

    /**
     * Gets the text property value. The text property
     * @return string|null
    */
    public function getText(): ?string {
        $val = $this->getBackingStore()->get('text');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Gets the verdict property value. The verdict property
     * @return PreviewSendVerdict|null
    */
    public function getVerdict(): ?PreviewSendVerdict {
        $val = $this->getBackingStore()->get('verdict');
        if (is_null($val) || $val instanceof PreviewSendVerdict) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'verdict'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('buttons', $this->getButtons());
        $writer->writeEnumValue('deferralCause', $this->getDeferralCause());
        $writer->writeDateTimeValue('deferredUntil', $this->getDeferredUntil());
        $writer->writeEnumValue('holdReason', $this->getHoldReason());
        $writer->writeStringValue('html', $this->getHtml());
        $writer->writeStringValue('imageUrl', $this->getImageUrl());
        $writer->writeStringValue('renderError', $this->getRenderError());
        $writer->writeEnumValue('skippedReason', $this->getSkippedReason());
        $writer->writeStringValue('subject', $this->getSubject());
        $writer->writeStringValue('text', $this->getText());
        $writer->writeEnumValue('verdict', $this->getVerdict());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the buttons property value. The buttons property
     * @param array<PreviewMessageButton>|null $value Value to set for the buttons property.
    */
    public function setButtons(?array $value): void {
        $this->getBackingStore()->set('buttons', $value);
    }

    /**
     * Sets the deferralCause property value. Why the send would wait until `deferredUntil`.
     * @param DeferralCause|null $value Value to set for the deferralCause property.
    */
    public function setDeferralCause(?DeferralCause $value): void {
        $this->getBackingStore()->set('deferralCause', $value);
    }

    /**
     * Sets the deferredUntil property value. The deferredUntil property
     * @param DateTime|null $value Value to set for the deferredUntil property.
    */
    public function setDeferredUntil(?DateTime $value): void {
        $this->getBackingStore()->set('deferredUntil', $value);
    }

    /**
     * Sets the holdReason property value. Why the send would be held: its Sending setup is not ready.
     * @param HoldReason|null $value Value to set for the holdReason property.
    */
    public function setHoldReason(?HoldReason $value): void {
        $this->getBackingStore()->set('holdReason', $value);
    }

    /**
     * Sets the html property value. The html property
     * @param string|null $value Value to set for the html property.
    */
    public function setHtml(?string $value): void {
        $this->getBackingStore()->set('html', $value);
    }

    /**
     * Sets the imageUrl property value. The imageUrl property
     * @param string|null $value Value to set for the imageUrl property.
    */
    public function setImageUrl(?string $value): void {
        $this->getBackingStore()->set('imageUrl', $value);
    }

    /**
     * Sets the renderError property value. Why the message cannot be rendered for the Contact, in the renderer's words.
     * @param string|null $value Value to set for the renderError property.
    */
    public function setRenderError(?string $value): void {
        $this->getBackingStore()->set('renderError', $value);
    }

    /**
     * Sets the skippedReason property value. Why the send would be skipped for its recipients.
     * @param SkippedReason|null $value Value to set for the skippedReason property.
    */
    public function setSkippedReason(?SkippedReason $value): void {
        $this->getBackingStore()->set('skippedReason', $value);
    }

    /**
     * Sets the subject property value. The subject property
     * @param string|null $value Value to set for the subject property.
    */
    public function setSubject(?string $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

    /**
     * Sets the text property value. The text property
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

    /**
     * Sets the verdict property value. The verdict property
     * @param PreviewSendVerdict|null $value Value to set for the verdict property.
    */
    public function setVerdict(?PreviewSendVerdict $value): void {
        $this->getBackingStore()->set('verdict', $value);
    }

}
