<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The message to lint
*/
class LintEmailInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new LintEmailInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return LintEmailInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): LintEmailInput {
        return new LintEmailInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the doc property value. The email's document: BlockNote's `Block[]` restricted to the Email blocks, as the JSONSchema `email_schema` returns describes it. It is checked and rendered to HTML with the styleand the preview text as a save would, then linted. A document or a style that cannot berendered is an error finding with the reason.
     * @return array<EmailBlock>|null
    */
    public function getDoc(): ?array {
        $val = $this->getBackingStore()->get('doc');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EmailBlock::class);
            /** @var array<EmailBlock>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'doc'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'doc' => fn(ParseNode $n) => $o->setDoc($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'fromEmail' => fn(ParseNode $n) => $o->setFromEmail($n->getStringValue()),
            'previewText' => fn(ParseNode $n) => $o->setPreviewText($n->getStringValue()),
            'style' => fn(ParseNode $n) => $o->setStyle($n->getObjectValue([MessageStyleInput::class, 'createFromDiscriminatorValue'])),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getStringValue()),
        ];
    }

    /**
     * Gets the fromEmail property value. The sender email address the message goes out with (a Broadcast's `fromEmail`, else itsintegration's), checked as a sender: a no-reply address is a warning. Leave it out for aTemplate, whose sender is chosen when it is sent.
     * @return string|null
    */
    public function getFromEmail(): ?string {
        $val = $this->getBackingStore()->get('fromEmail');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromEmail'");
    }

    /**
     * Gets the previewText property value. The preview text: the line an inbox shows after the subject, with Liquid merge tags. The bodycarries it as its first, hidden element, which the lint reads as the preheader
     * @return string|null
    */
    public function getPreviewText(): ?string {
        $val = $this->getBackingStore()->get('previewText');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previewText'");
    }

    /**
     * Gets the style property value. The message's style. Left out, the Workspace's Brand kit's: what a save without one takes
     * @return MessageStyleInput|null
    */
    public function getStyle(): ?MessageStyleInput {
        $val = $this->getBackingStore()->get('style');
        if (is_null($val) || $val instanceof MessageStyleInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'style'");
    }

    /**
     * Gets the subject property value. Subject line, with Liquid merge tags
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('doc', $this->getDoc());
        $writer->writeStringValue('fromEmail', $this->getFromEmail());
        $writer->writeStringValue('previewText', $this->getPreviewText());
        $writer->writeObjectValue('style', $this->getStyle());
        $writer->writeStringValue('subject', $this->getSubject());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the doc property value. The email's document: BlockNote's `Block[]` restricted to the Email blocks, as the JSONSchema `email_schema` returns describes it. It is checked and rendered to HTML with the styleand the preview text as a save would, then linted. A document or a style that cannot berendered is an error finding with the reason.
     * @param array<EmailBlock>|null $value Value to set for the doc property.
    */
    public function setDoc(?array $value): void {
        $this->getBackingStore()->set('doc', $value);
    }

    /**
     * Sets the fromEmail property value. The sender email address the message goes out with (a Broadcast's `fromEmail`, else itsintegration's), checked as a sender: a no-reply address is a warning. Leave it out for aTemplate, whose sender is chosen when it is sent.
     * @param string|null $value Value to set for the fromEmail property.
    */
    public function setFromEmail(?string $value): void {
        $this->getBackingStore()->set('fromEmail', $value);
    }

    /**
     * Sets the previewText property value. The preview text: the line an inbox shows after the subject, with Liquid merge tags. The bodycarries it as its first, hidden element, which the lint reads as the preheader
     * @param string|null $value Value to set for the previewText property.
    */
    public function setPreviewText(?string $value): void {
        $this->getBackingStore()->set('previewText', $value);
    }

    /**
     * Sets the style property value. The message's style. Left out, the Workspace's Brand kit's: what a save without one takes
     * @param MessageStyleInput|null $value Value to set for the style property.
    */
    public function setStyle(?MessageStyleInput $value): void {
        $this->getBackingStore()->set('style', $value);
    }

    /**
     * Sets the subject property value. Subject line, with Liquid merge tags
     * @param string|null $value Value to set for the subject property.
    */
    public function setSubject(?string $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

}
