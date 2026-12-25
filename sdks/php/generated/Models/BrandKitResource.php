<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The Workspace's Brand kit (ADR 0040): its colors, fonts, logo, website, button style and footer (the paragraphs a new message starts with, ADR 0255).It sets the style a message starts with (ADR 0218): a message written without a `style` takesits colors, fonts and button style.Its values are copied into a message when the message is authored, so saving it never changes amessage already written. A Workspace that has not saved one has the defaults and `saved` false.
*/
class BrandKitResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BrandKitResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BrandKitResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BrandKitResource {
        return new BrandKitResource();
    }

    /**
     * Gets the accentColor property value. Brand color of buttons and links, `#rrggbb`
     * @return string|null
    */
    public function getAccentColor(): ?string {
        $val = $this->getBackingStore()->get('accentColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'accentColor'");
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
     * Gets the backgroundColor property value. Color of the message background, `#rrggbb`
     * @return string|null
    */
    public function getBackgroundColor(): ?string {
        $val = $this->getBackingStore()->get('backgroundColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'backgroundColor'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the bodyFont property value. Font of body text: a CSS font-family list of web-safe families
     * @return string|null
    */
    public function getBodyFont(): ?string {
        $val = $this->getBackingStore()->get('bodyFont');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bodyFont'");
    }

    /**
     * Gets the buttonRadius property value. Corner radius of a button in pixels, 0 to 32
     * @return int|null
    */
    public function getButtonRadius(): ?int {
        $val = $this->getBackingStore()->get('buttonRadius');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'buttonRadius'");
    }

    /**
     * Gets the buttonTextColor property value. Color of the text on a button, `#rrggbb`
     * @return string|null
    */
    public function getButtonTextColor(): ?string {
        $val = $this->getBackingStore()->get('buttonTextColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'buttonTextColor'");
    }

    /**
     * Gets the defaultFooter property value. The default footer, in the Instance's language: what `footer` is while none is set, and what a save restores it to
     * @return array<EmailBlock>|null
    */
    public function getDefaultFooter(): ?array {
        $val = $this->getBackingStore()->get('defaultFooter');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EmailBlock::class);
            /** @var array<EmailBlock>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'defaultFooter'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'accentColor' => fn(ParseNode $n) => $o->setAccentColor($n->getStringValue()),
            'backgroundColor' => fn(ParseNode $n) => $o->setBackgroundColor($n->getStringValue()),
            'bodyFont' => fn(ParseNode $n) => $o->setBodyFont($n->getStringValue()),
            'buttonRadius' => fn(ParseNode $n) => $o->setButtonRadius($n->getIntegerValue()),
            'buttonTextColor' => fn(ParseNode $n) => $o->setButtonTextColor($n->getStringValue()),
            'defaultFooter' => fn(ParseNode $n) => $o->setDefaultFooter($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'footer' => fn(ParseNode $n) => $o->setFooter($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'footerWarnings' => fn(ParseNode $n) => $o->setFooterWarnings($n->getCollectionOfObjectValues([LintFinding::class, 'createFromDiscriminatorValue'])),
            'headingFont' => fn(ParseNode $n) => $o->setHeadingFont($n->getStringValue()),
            'logoUrl' => fn(ParseNode $n) => $o->setLogoUrl($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'saved' => fn(ParseNode $n) => $o->setSaved($n->getBooleanValue()),
            'textColor' => fn(ParseNode $n) => $o->setTextColor($n->getStringValue()),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'websiteUrl' => fn(ParseNode $n) => $o->setWebsiteUrl($n->getStringValue()),
        ];
    }

    /**
     * Gets the footer property value. The footer a new message and a new marketing Template start with (ADR 0255): paragraphs of Email blocks, as a message's `doc`, carrying `{{ unsubscribe_url }}` and the Postal address, `{{ postal_address }}` in its country's layout or `{{ postal_address_line }}` on one line, as variables. The default footer while the Workspace has set none
     * @return array<EmailBlock>|null
    */
    public function getFooter(): ?array {
        $val = $this->getBackingStore()->get('footer');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EmailBlock::class);
            /** @var array<EmailBlock>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'footer'");
    }

    /**
     * Gets the footerWarnings property value. The lint's warnings over the footer (ADR 0255): the tag it lacks, which the send would add to a message that starts from it. Never blocks a save
     * @return array<LintFinding>|null
    */
    public function getFooterWarnings(): ?array {
        $val = $this->getBackingStore()->get('footerWarnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, LintFinding::class);
            /** @var array<LintFinding>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'footerWarnings'");
    }

    /**
     * Gets the headingFont property value. Font of headings: a CSS font-family list of web-safe families
     * @return string|null
    */
    public function getHeadingFont(): ?string {
        $val = $this->getBackingStore()->get('headingFont');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'headingFont'");
    }

    /**
     * Gets the logoUrl property value. Address (http or https) of the logo image; empty for none
     * @return string|null
    */
    public function getLogoUrl(): ?string {
        $val = $this->getBackingStore()->get('logoUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'logoUrl'");
    }

    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119): a save names it. A Brand kit not saved yet is revision 1
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the saved property value. False until the Brand kit is first saved; the values are then the defaults
     * @return bool|null
    */
    public function getSaved(): ?bool {
        $val = $this->getBackingStore()->get('saved');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'saved'");
    }

    /**
     * Gets the textColor property value. Color of text, `#rrggbb`
     * @return string|null
    */
    public function getTextColor(): ?string {
        $val = $this->getBackingStore()->get('textColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'textColor'");
    }

    /**
     * Gets the updatedAt property value. When the Brand kit was last saved; null while it is not saved
     * @return Timestamp|null
    */
    public function getUpdatedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Gets the websiteUrl property value. Address (https) of the business's website, where the starter Templates' buttons link; empty for none. Link a message there rather than to a placeholder
     * @return string|null
    */
    public function getWebsiteUrl(): ?string {
        $val = $this->getBackingStore()->get('websiteUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'websiteUrl'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('accentColor', $this->getAccentColor());
        $writer->writeStringValue('backgroundColor', $this->getBackgroundColor());
        $writer->writeStringValue('bodyFont', $this->getBodyFont());
        $writer->writeIntegerValue('buttonRadius', $this->getButtonRadius());
        $writer->writeStringValue('buttonTextColor', $this->getButtonTextColor());
        $writer->writeCollectionOfObjectValues('defaultFooter', $this->getDefaultFooter());
        $writer->writeCollectionOfObjectValues('footer', $this->getFooter());
        $writer->writeCollectionOfObjectValues('footerWarnings', $this->getFooterWarnings());
        $writer->writeStringValue('headingFont', $this->getHeadingFont());
        $writer->writeStringValue('logoUrl', $this->getLogoUrl());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeBooleanValue('saved', $this->getSaved());
        $writer->writeStringValue('textColor', $this->getTextColor());
        $writer->writeObjectValue('updatedAt', $this->getUpdatedAt());
        $writer->writeStringValue('websiteUrl', $this->getWebsiteUrl());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the accentColor property value. Brand color of buttons and links, `#rrggbb`
     * @param string|null $value Value to set for the accentColor property.
    */
    public function setAccentColor(?string $value): void {
        $this->getBackingStore()->set('accentColor', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the backgroundColor property value. Color of the message background, `#rrggbb`
     * @param string|null $value Value to set for the backgroundColor property.
    */
    public function setBackgroundColor(?string $value): void {
        $this->getBackingStore()->set('backgroundColor', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the bodyFont property value. Font of body text: a CSS font-family list of web-safe families
     * @param string|null $value Value to set for the bodyFont property.
    */
    public function setBodyFont(?string $value): void {
        $this->getBackingStore()->set('bodyFont', $value);
    }

    /**
     * Sets the buttonRadius property value. Corner radius of a button in pixels, 0 to 32
     * @param int|null $value Value to set for the buttonRadius property.
    */
    public function setButtonRadius(?int $value): void {
        $this->getBackingStore()->set('buttonRadius', $value);
    }

    /**
     * Sets the buttonTextColor property value. Color of the text on a button, `#rrggbb`
     * @param string|null $value Value to set for the buttonTextColor property.
    */
    public function setButtonTextColor(?string $value): void {
        $this->getBackingStore()->set('buttonTextColor', $value);
    }

    /**
     * Sets the defaultFooter property value. The default footer, in the Instance's language: what `footer` is while none is set, and what a save restores it to
     * @param array<EmailBlock>|null $value Value to set for the defaultFooter property.
    */
    public function setDefaultFooter(?array $value): void {
        $this->getBackingStore()->set('defaultFooter', $value);
    }

    /**
     * Sets the footer property value. The footer a new message and a new marketing Template start with (ADR 0255): paragraphs of Email blocks, as a message's `doc`, carrying `{{ unsubscribe_url }}` and the Postal address, `{{ postal_address }}` in its country's layout or `{{ postal_address_line }}` on one line, as variables. The default footer while the Workspace has set none
     * @param array<EmailBlock>|null $value Value to set for the footer property.
    */
    public function setFooter(?array $value): void {
        $this->getBackingStore()->set('footer', $value);
    }

    /**
     * Sets the footerWarnings property value. The lint's warnings over the footer (ADR 0255): the tag it lacks, which the send would add to a message that starts from it. Never blocks a save
     * @param array<LintFinding>|null $value Value to set for the footerWarnings property.
    */
    public function setFooterWarnings(?array $value): void {
        $this->getBackingStore()->set('footerWarnings', $value);
    }

    /**
     * Sets the headingFont property value. Font of headings: a CSS font-family list of web-safe families
     * @param string|null $value Value to set for the headingFont property.
    */
    public function setHeadingFont(?string $value): void {
        $this->getBackingStore()->set('headingFont', $value);
    }

    /**
     * Sets the logoUrl property value. Address (http or https) of the logo image; empty for none
     * @param string|null $value Value to set for the logoUrl property.
    */
    public function setLogoUrl(?string $value): void {
        $this->getBackingStore()->set('logoUrl', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119): a save names it. A Brand kit not saved yet is revision 1
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the saved property value. False until the Brand kit is first saved; the values are then the defaults
     * @param bool|null $value Value to set for the saved property.
    */
    public function setSaved(?bool $value): void {
        $this->getBackingStore()->set('saved', $value);
    }

    /**
     * Sets the textColor property value. Color of text, `#rrggbb`
     * @param string|null $value Value to set for the textColor property.
    */
    public function setTextColor(?string $value): void {
        $this->getBackingStore()->set('textColor', $value);
    }

    /**
     * Sets the updatedAt property value. When the Brand kit was last saved; null while it is not saved
     * @param Timestamp|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

    /**
     * Sets the websiteUrl property value. Address (https) of the business's website, where the starter Templates' buttons link; empty for none. Link a message there rather than to a placeholder
     * @param string|null $value Value to set for the websiteUrl property.
    */
    public function setWebsiteUrl(?string $value): void {
        $this->getBackingStore()->set('websiteUrl', $value);
    }

}
